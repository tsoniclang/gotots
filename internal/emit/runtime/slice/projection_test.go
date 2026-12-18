package slice_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/emit/api"
	runtimeemission "github.com/tsoniclang/gotots/internal/emit/runtime"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
	corefixture "github.com/tsoniclang/gotots/internal/testfixture/tsoniccore"
)

func TestRuntimeSliceProjectionPreservesBidirectionalAlias(t *testing.T) {
	abi, err := api.NewScalarABI(
		api.IntegerRepresentationNumber,
		api.NativeIntegerWidth64,
	)
	if err != nil {
		t.Fatal(err)
	}
	assembled, err := runtimeemission.AssemblePackage(
		tsgo.NewFactory(),
		abi,
		map[api.RuntimeSymbol]struct{}{
			api.RuntimeSliceProjection:   {},
			api.RuntimeSliceFromRegion:   {},
			api.RuntimeSliceAddress:      {},
			api.RuntimeSliceArrayPointer: {},
			api.RuntimeRegionRead:        {},
			api.RuntimeRegionWrite:       {},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	workingDirectory := t.TempDir()
	client, err := tsgo.StartClient(repositoryRoot(), workingDirectory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := client.Close(); closeErr != nil {
			t.Errorf("close TS-Go client: %v", closeErr)
		}
	})
	var targetPaths []string
	var sliceSource string
	for _, file := range assembled.Files() {
		source, printErr := client.PrintNode(
			file.SourceFile(),
			tsgo.PrintOptions{},
		)
		if printErr != nil {
			t.Fatal(printErr)
		}
		targetPath := filepath.Join(
			workingDirectory,
			filepath.FromSlash(file.OutputPath()),
		)
		writeFile(t, targetPath, source)
		targetPaths = append(targetPaths, targetPath)
		if file.OutputPath() == "runtime/slice.ts" {
			sliceSource = source
		}
	}
	for _, fragment := range []string{
		"export class RuntimeSliceProjection<F, T> extends RuntimeSlice<T>",
		"override get(index: number | bigint): T",
		"this.source.set(index, this.toSource(value))",
		"this.source.slice(low, high, max)",
		"this.source.append(this.sourceZero, converted)",
		"this.source.appendOne(this.sourceZero, converted)",
		"projectPointer<F, T>",
		"viewPointer<T, GoArray<T, N>>",
		"override $arrayLocation",
	} {
		if !strings.Contains(sliceSource, fragment) {
			t.Fatalf("projected slice runtime lacks %q:\n%s", fragment, sliceSource)
		}
	}
	runnerPath := filepath.Join(workingDirectory, "runner.ts")
	writeFile(t, runnerPath, `import {
  goSliceFromRegion,
  RuntimeSlice,
  RuntimeSliceProjection,
} from "./runtime/slice.js";

const source = RuntimeSlice.make<bigint>(2, 4, 0n);
source.set(0, 1n);
source.set(1, 2n);
const target = new RuntimeSliceProjection<bigint, number>(
  source,
  (value) => Number(value),
  (value) => BigInt(value),
  0n,
  0,
);
const alias = target.slice(1, null, null);
target.set(1, 7);
console.log(source.get(1), alias.get(0));
source.set(1, 9n);
console.log(target.get(1), alias.get(0));

const reused = target.appendOne(0, 5);
console.log(reused.length, source.slice(0, 3, null).get(2));
const grown = target.append(0, [5, 6, 7]);
grown.set(0, 11);
console.log(grown.length, grown.capacity, grown.get(4), source.get(0));

const copied = RuntimeSlice.make<number>(2, null, 0);
console.log(RuntimeSlice.copy(copied, target), copied.get(0), copied.get(1));
copied.set(0, 13);
console.log(RuntimeSlice.copy(target, copied), source.get(0), source.get(1));

const nilSource = RuntimeSlice.nil<bigint>();
const nilTarget = new RuntimeSliceProjection<bigint, number>(
  nilSource,
  Number,
  BigInt,
  0n,
  0,
);
console.log(nilTarget.isNil(), nilTarget.length, nilTarget.capacity);
const offset = 9007199254740993n;
const reads: bigint[] = [];
const stop = new Error("stop before dereference");
const region = goSliceFromRegion<number>({
  kind: "pointer", offset,
  at(index) { reads.push(BigInt(index)); throw stop; },
}, 1n, 2n);
for (const view of [region, region.slice(0, 1, 1)]) {
  try {
    view.appendOne(0, 12);
    throw new Error("missing write or prefix read");
  } catch (error) {
    if (error !== stop) throw error;
  }
}
if (reads.length !== 2 || reads[0] !== offset + 1n || reads[1] !== offset) {
  throw new Error("wrong region offset on reuse or growth");
}
const detached = region.slice(0, 0, 0).appendOne(0, 7);
if (reads.length !== 2 || detached.get(0) !== 7) throw new Error("empty region grew incorrectly");
`)
	targetPaths = append(targetPaths, runnerPath)
	if err := corefixture.InstallResolutionOnly(workingDirectory); err != nil {
		t.Fatal(err)
	}
	writeFile(
		t,
		filepath.Join(workingDirectory, "package.json"),
		"{\"type\":\"module\"}\n",
	)
	typecheck(t, workingDirectory, targetPaths)
	output := run(
		t,
		workingDirectory,
		"node",
		filepath.Join(workingDirectory, "out", "runner.js"),
	)
	const expected = "7n 7\n9 9\n3 5n\n5 8 7 1n\n2 1 9\n2 13n 9n\ntrue 0 0\n"
	if output != expected {
		t.Fatalf("projected slice output = %q, want %q", output, expected)
	}
}
