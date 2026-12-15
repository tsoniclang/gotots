package provider_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tsoniclang/gotots/internal/emit"
	"github.com/tsoniclang/gotots/internal/load"
)

func TestNotifyContextPreservesCanonicalContextAndError(t *testing.T) {
	project := t.TempDir()
	writeProgramFile(
		t,
		filepath.Join(project, "go.mod"),
		"module example.com/signalcontext\n\ngo 1.28\n",
	)
	writeProgramFile(t, filepath.Join(project, "source.go"), `package signalcontext

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"time"
)

type blockingFailure struct { mutex *sync.Mutex }

func (failure *blockingFailure) Error() string {
	failure.mutex.Lock()
	failure.mutex.Unlock()
	return "parent failed"
}

type fixedContext struct { failure error }

func (*fixedContext) Deadline() (time.Time, bool) { return time.Time{}, false }
func (*fixedContext) Done() <-chan struct{} { return nil }
func (source *fixedContext) Err() error { return source.failure }
func (*fixedContext) Value(any) any { return nil }

func Result() (bool, string, string) {
	parent := &fixedContext{
		failure: &blockingFailure{mutex: new(sync.Mutex)},
	}
	parentMessage := parent.Err().Error()
	child, stop := signal.NotifyContext(parent, os.Interrupt)
	stop()
	childMessage := ""
	if failure := child.Err(); failure != nil {
		childMessage = failure.Error()
	}
	return child != nil, parentMessage, childMessage
}

var _ context.Context = (*fixedContext)(nil)
`)
	program, err := load.Load(context.Background(), load.Request{
		Directory:    project,
		Pattern:      ".",
		BuildProfile: linkedProviderBuildProfile(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	options := providerNumberOptions(program.SourceDigest())
	options.StandardLibrary = linkedProviderCertificate(t)
	// The context formatting family is implemented: the NotifyContext
	// construction chain compiles through the used-provider closure with
	// the canonical context and error profile preserved.
	emission, err := emit.CompileWithOptions(
		program,
		[]emit.Root{mustProviderRoot(
			t,
			program.Roots()[0].Types().Scope().Lookup("Result"),
		)},
		options,
	)
	if err != nil {
		t.Fatalf("implemented context family failed the closure gate: %v", err)
	}
	if len(emission.Files()) == 0 {
		t.Fatal("signal context compilation emitted no target files")
	}
}

func TestSignalChannelPreservesDynamicIdentity(t *testing.T) {
	project := t.TempDir()
	writeProgramFile(t, filepath.Join(project, "go.mod"), "module example.com/signals\n\ngo 1.28\n")
	writeProgramFile(t, filepath.Join(project, "source.go"), `package signals

import (
	"os"
	"os/signal"
	"syscall"
)

type peer struct{}
func (peer) Signal() {}
func (peer) String() string { return "interrupt" }

func Listen(all bool) func() bool {
	channel := make(chan os.Signal, 1)
	if all {
		signal.Notify(channel)
	} else {
		signal.Notify(channel, peer{}, syscall.SIGINT)
	}
	signal.Reset(peer{})
	return func() bool {
		signal.Stop(channel)
		select {
		case value := <-channel:
			number, ok := value.(syscall.Signal)
			return ok && number == syscall.SIGINT && value == syscall.SIGINT && !signal.Ignored(value)
		default:
			return false
		}
	}
}
`)
	program, err := load.Load(context.Background(), load.Request{
		Directory: project, Pattern: ".", BuildProfile: linkedProviderBuildProfile(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	options := providerNumberOptions(program.SourceDigest())
	options.StandardLibrary = linkedProviderCertificate(t)
	root := mustProviderRoot(t, program.Roots()[0].Types().Scope().Lookup("Listen"))
	emission, err := emit.CompileWithOptions(program, []emit.Root{root}, options)
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	artifacts := materializeArtifacts(t, emission, directory)
	waveThreeTypecheck(t, directory, artifacts.paths)
	for _, file := range emission.Files() {
		if file.Kind() != emit.TargetFilePackageAssembly || file.PackageName() != "signals" {
			continue
		}
		module := "./" + strings.TrimSuffix(file.OutputPath(), ".ts") + ".js"
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, "node", "--input-type=module", "-e", `
import { Listen } from "`+module+`";
const count = process.listenerCount("SIGINT");
const selected = Listen(false);
const all = Listen(true);
process.emit("SIGINT", "SIGINT");
const selectedOK = selected();
const allOK = all();
if (!selectedOK) throw new Error("selected registration lost the signal or its dynamic identity");
if (!allOK) throw new Error("all-signal registration lost the signal or its dynamic identity");
if (process.listenerCount("SIGINT") !== count) throw new Error("signal listener leaked");
`)
		command.Dir = filepath.Join(directory, "out")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("generated signal delivery: %v\n%s", err, output)
		}
		return
	}
	t.Fatal("signals assembly missing")
}
