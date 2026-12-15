package emit_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/emit"
	"github.com/tsoniclang/gotots/internal/load"
)

func TestSerialExecutionRunsImmediatelyAndRejectsBlocking(t *testing.T) {
	directory := t.TempDir()
	writeProgramFile(
		t,
		filepath.Join(directory, "go.mod"),
		"module example.com/serialexecution\n\ngo 1.28\n",
	)
	writeProgramFile(t, filepath.Join(directory, "source.go"), `package serialexecution

func Run() int32 {
	values := make(chan int32, 1)
	go func() { values <- 1 }()
	select {
	case value := <-values:
		return value
	default:
		return -1
	}
}

func Block() {
	values := make(chan int32)
	values <- 1
}
`)
	program, err := load.Load(context.Background(), load.Request{
		Directory: directory,
		Pattern:   ".",
	})
	if err != nil {
		t.Fatal(err)
	}
	root, err := emit.NewRoot(
		program.Roots()[0].Types().Scope().Lookup("Run"),
	)
	if err != nil {
		t.Fatal(err)
	}
	blockRoot, err := emit.NewRoot(
		program.Roots()[0].Types().Scope().Lookup("Block"),
	)
	if err != nil {
		t.Fatal(err)
	}
	emission, err := emit.CompileWithOptions(program, []emit.Root{root, blockRoot}, inlineOptions(program))
	if err != nil {
		t.Fatal(err)
	}
	workingDirectory := t.TempDir()
	artifacts := materializeArtifacts(t, emission, workingDirectory)
	for _, forbidden := range []string{
		"Promise<",
		"async ",
		"await ",
		"GoScheduler",
	} {
		if strings.Contains(artifacts.printed, forbidden) {
			t.Fatalf(
				"serial execution emitted %q:\n%s",
				forbidden,
				artifacts.printed,
			)
		}
	}
	runner := filepath.Join(workingDirectory, "runner.ts")
	writeProgramFile(t, runner, `import "./program.js";
import { Block, Run } from "`+artifacts.sourceModule+`";
let boundary = "missing";
try {
    Block();
} catch (failure) {
    if (!(failure instanceof Error)) throw failure;
    boundary = failure.message;
}
console.log(String(Run()) + "|" + boundary);
`)
	writeProgramFile(
		t,
		filepath.Join(workingDirectory, "package.json"),
		"{\"type\":\"module\"}\n",
	)
	paths := append(artifacts.paths, runner)
	waveThreeTypecheck(t, workingDirectory, paths)
	if output := runProgram(
		t,
		workingDirectory,
		"node",
		filepath.Join(workingDirectory, "out", "runner.js"),
	); output != "1|serial channel send would block\n" {
		t.Fatalf("serial execution output = %q", output)
	}
}

func TestRecoverDistinguishesGoPanicsFromUnsupportedSuspension(t *testing.T) {
	directory := t.TempDir()
	writeProgramFile(t, filepath.Join(directory, "go.mod"), "module example.com/blocking\n\ngo 1.28\n")
	writeProgramFile(t, filepath.Join(directory, "source.go"), `package blocking

func Probe(mode int32) (caught bool) {
	defer func() { caught = recover() != nil }()
	var values chan int32
	if mode >= 2 {
		values = make(chan int32, 1)
	}
	switch mode {
	case 0:
		values <- 1
	case 1, 2:
		<-values
	case 3:
		values <- 1
		values <- 2
	case 4:
		select {
		case <-values:
		}
	case 5:
		close(values)
		values <- 1
	}
	return false
}
`)
	program, err := load.Load(context.Background(), load.Request{
		Directory: directory,
		Pattern:   ".",
	})
	if err != nil {
		t.Fatal(err)
	}
	root, err := emit.NewRoot(program.Roots()[0].Types().Scope().Lookup("Probe"))
	if err != nil {
		t.Fatal(err)
	}
	emission, err := emit.Compile(program, []emit.Root{root})
	if err != nil {
		t.Fatal(err)
	}
	workingDirectory := t.TempDir()
	artifacts := materializeArtifacts(t, emission, workingDirectory)
	writeProgramFile(t, filepath.Join(workingDirectory, "package.json"), "{\"type\":\"module\"}\n")
	runner := filepath.Join(workingDirectory, "runner.ts")
	writeProgramFile(t, runner, `import "./program.js";
import { Probe } from "`+artifacts.sourceModule+`";
for (let mode = 0; mode <= 5; mode++) {
    try {
        console.log("returned " + String(Probe(mode)));
    } catch (failure) {
        if (!(failure instanceof Error)) throw failure;
        console.log(failure.message);
    }
}
`)
	waveThreeTypecheck(t, workingDirectory, append(artifacts.paths, runner))
	output := runProgram(t, workingDirectory, "node", filepath.Join(workingDirectory, "out", "runner.js"))
	const want = `serial channel send would block
serial channel receive would block
serial channel receive would block
serial channel send would block
serial select would block
returned true
`
	if output != want {
		t.Fatalf("suspension and recovery outcomes = %q, want %q", output, want)
	}
}
