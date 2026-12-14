package emit_test

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/emit"
	"github.com/tsoniclang/gotots/internal/load"
)

func TestNestedBreakTargetsPrintTypecheckAndExecuteDifferentially(t *testing.T) {
	project := t.TempDir()
	writeProgramFile(t, filepath.Join(project, "go.mod"), `module example.com/nestedcontrol

go 1.28
`)
	writeProgramFile(t, filepath.Join(project, "source.go"), `package nestedcontrol

func LoopInsideSwitch(value int) int {
	total := 0
	switch value {
	case 0:
		fallthrough
	case 1:
		for {
			total++
			break
		}
		total += 10
	}
	return total
}

func SwitchInsideLoop() int {
	total := 0
outer:
	for index := 0; index < 2; index++ {
		switch index {
		case 0:
			total++
			break
		}
		total += 10
		if total > 100 {
			break outer
		}
	}
	return total
}

func ExplicitBreak(value int) int {
	total := 0
	switch value {
	case 0:
		total++
		fallthrough
	case 1:
		total += 10
		break
	}
	return total
}

func ContinueThroughSwitch() int {
	total := 0
	for index := 0; index < 3; index++ {
		switch index {
		case 0:
			fallthrough
		case 1:
			continue
		default:
			total += 10
		}
		total++
	}
	return total
}

func ArraySwitch(value [1]int) int {
	switch value {
	case [1]int{0}:
		fallthrough
	case [1]int{1}:
		return 1
	default:
		return 2
	}
}

type Key string
const first Key = "first"
var calls int

func later() Key { calls++; return "next" }

func StringSwitch(value string) int {
	switch value {
	case "M" + "ap":
		return 1
	case "\xff\x00":
		return 2
	case "é😀":
		return 3
	default:
		return 4
	}
}

func KeySwitch(value Key) int {
	calls = 0
	switch value {
	case first:
		fallthrough
	case later():
		return calls + 1
	default:
		return calls + 2
	}
}

func Audit() (int, int, int, int, int, int, int) {
	strings := StringSwitch("Map")*1000 + StringSwitch("\xff\x00")*100 + StringSwitch("é😀")*10 + StringSwitch("é")
	keys := KeySwitch("first")*100 + KeySwitch("next")*10 + KeySwitch("other")
	return LoopInsideSwitch(0), SwitchInsideLoop(), ExplicitBreak(0), ContinueThroughSwitch(), ArraySwitch([1]int{0}), strings, keys
}
`)

	program, err := load.Load(context.Background(), load.Request{
		Directory: project,
		Pattern:   ".",
	})
	if err != nil {
		t.Fatal(err)
	}
	root, err := emit.NewRoot(
		program.Roots()[0].Types().Scope().Lookup("Audit"),
	)
	if err != nil {
		t.Fatal(err)
	}
	emission, err := emit.Compile(program, []emit.Root{root})
	if err != nil {
		t.Fatal(err)
	}
	workingDirectory := t.TempDir()
	artifacts := materializeArtifacts(t, emission, workingDirectory)
	for name, label := range map[string]string{"StringSwitch": "Map", "KeySwitch": "first"} {
		target := targetFunctionText(t, artifacts.printed, name)
		if !strings.Contains(target, "case \""+label+"\":") || strings.Contains(target, "case GoString.fromText(") {
			t.Fatalf("%s must compare constant labels as native bytes:\n%s", name, target)
		}
	}
	fallthroughTarget := targetFunctionText(
		t,
		artifacts.printed,
		"LoopInsideSwitch",
	)
	if strings.Contains(fallthroughTarget, "switchMatch") {
		t.Fatalf(
			"primitive fallthrough switch retained conditional matching:\n%s",
			fallthroughTarget,
		)
	}
	if !strings.Contains(fallthroughTarget, "switch (value)") {
		t.Fatalf(
			"primitive fallthrough switch is not native:\n%s",
			fallthroughTarget,
		)
	}
	arrayTarget := targetFunctionText(t, artifacts.printed, "ArraySwitch")
	if !strings.Contains(arrayTarget, "switchMatch") {
		t.Fatalf(
			"custom-equality fallthrough switch lost conditional matching:\n%s",
			arrayTarget,
		)
	}
	if strings.Contains(
		artifacts.printed,
		"break controlTarget;\n                }\n                total",
	) {
		t.Fatalf("inner loop break escaped to the outer switch:\n%s", artifacts.printed)
	}

	runner := filepath.Join(workingDirectory, "runner.ts")
	writeProgramFile(t, runner, `import "./program.js";
import { Audit } from "`+sourceModuleForExport(
		t,
		artifacts,
		workingDirectory,
		"Audit",
	)+`";

const values = Audit();
console.log(values.map(String).join(","));
`)
	writeProgramFile(
		t,
		filepath.Join(workingDirectory, "package.json"),
		"{\"type\":\"module\"}\n",
	)
	waveThreeTypecheck(t, workingDirectory, append(artifacts.paths, runner))
	targetOutput := runProgram(
		t,
		workingDirectory,
		"node",
		filepath.Join(workingDirectory, "out", "runner.js"),
	)

	goRunner := filepath.Join(workingDirectory, "go-runner")
	writeProgramFile(t, filepath.Join(goRunner, "go.mod"), fmt.Sprintf(
		`module example.com/nestedcontrol-runner

go 1.28

require example.com/nestedcontrol v0.0.0

replace example.com/nestedcontrol => %s
`, filepath.ToSlash(project)))
	writeProgramFile(t, filepath.Join(goRunner, "main.go"), `package main

import (
	"fmt"

	"example.com/nestedcontrol"
)

func main() {
	loopInside, switchInside, explicitBreak, continued, arraySwitch, strings, keys := nestedcontrol.Audit()
	fmt.Printf("%d,%d,%d,%d,%d,%d,%d\n", loopInside, switchInside, explicitBreak, continued, arraySwitch, strings, keys)
}
`)
	goOutput := runProgram(
		t,
		goRunner,
		filepath.Join(runtime.GOROOT(), "bin", "go"),
		"run",
		".",
	)
	if targetOutput != goOutput {
		t.Fatalf(
			"nested control differs\nTypeScript: %q\nGo: %q",
			targetOutput,
			goOutput,
		)
	}
}
