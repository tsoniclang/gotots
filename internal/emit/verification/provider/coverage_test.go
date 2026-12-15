package provider_test

import (
	"context"
	"go/types"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/emit"
	"github.com/tsoniclang/gotots/internal/load"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func TestLinkedProviderDoesNotReconstructPrivateGoRepresentation(t *testing.T) {
	project := t.TempDir()
	writeProgramFile(
		t,
		filepath.Join(project, "go.mod"),
		"module example.com/providercoverage\n\ngo 1.28\n",
	)
	writeProgramFile(t, filepath.Join(project, "source.go"), `package providercoverage

import (
	"reflect"
	"slices"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"sync"
	"sync/atomic"
)

type Cell struct { Value int }

func Copy(value reflect.Value) reflect.Value {
	return value
}

func Zero() reflect.Value {
	var value reflect.Value
	return value
}

func Grow(values []Cell) []Cell {
	return slices.Grow(values, 2)
}

func PutBig(buffer []byte, value uint32) {
	binary.BigEndian.PutUint32(buffer, value)
}

func AppendLittle(buffer []byte, value uint32) []byte {
	return binary.LittleEndian.AppendUint32(buffer, value)
}

func NativeUint16(buffer []byte) uint16 {
	return binary.NativeEndian.Uint16(buffer)
}

func BigOrder() binary.ByteOrder {
	return binary.BigEndian
}

func FileWriter(file *os.File) io.Writer {
	return file
}

type BlockingString struct{}

func (value BlockingString) String() string {
	var mutex sync.Mutex
	mutex.Lock()
	return "ready"
}

func DynamicStringer(value BlockingString) fmt.Stringer {
	return value
}

func PathFailure(failure error) error {
	return &fs.PathError{Op: "open", Path: "/tmp/input", Err: failure}
}

func DeferredRecovery(mutex *sync.Mutex, flag *atomic.Bool) {
	defer mutex.Unlock()
	defer flag.Store(false)
}

func ProviderReceivers(mutex *sync.Mutex, builder *strings.Builder) int {
	mutex.Lock()
	defer mutex.Unlock()
	return builder.Len()
}

type ProviderState struct {
	Mutex sync.Mutex
	Builder strings.Builder
}

func StoredProviderReceivers(state *ProviderState) int {
	state.Mutex.Lock()
	defer state.Mutex.Unlock()
	return state.Builder.Len()
}

func MutexAddress(state *ProviderState) *sync.Mutex {
	return &state.Mutex
}

func BuilderAddress(state *ProviderState) *strings.Builder {
	return &state.Builder
}

func ObserveBuilder(builder *strings.Builder) {}

func LocalBuilder() string {
	var builder strings.Builder
	ObserveBuilder(&builder)
	builder.Grow(3)
	builder.WriteString("go")
	builder.WriteRune('!')
	return builder.String()
}
`)
	program, err := load.Load(context.Background(), load.Request{
		Directory:    project,
		Pattern:      ".",
		BuildProfile: linkedProviderBuildProfile(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	scope := program.Roots()[0].Types().Scope()
	copyRoot, err := emit.NewRoot(scope.Lookup("Copy"))
	if err != nil {
		t.Fatal(err)
	}
	zeroRoot, err := emit.NewRoot(scope.Lookup("Zero"))
	if err != nil {
		t.Fatal(err)
	}
	growRoot, err := emit.NewRoot(scope.Lookup("Grow"))
	if err != nil {
		t.Fatal(err)
	}
	putBigRoot, err := emit.NewRoot(scope.Lookup("PutBig"))
	if err != nil {
		t.Fatal(err)
	}
	appendLittleRoot, err := emit.NewRoot(scope.Lookup("AppendLittle"))
	if err != nil {
		t.Fatal(err)
	}
	bigOrderRoot, err := emit.NewRoot(scope.Lookup("BigOrder"))
	if err != nil {
		t.Fatal(err)
	}
	pathFailureRoot, err := emit.NewRoot(scope.Lookup("PathFailure"))
	if err != nil {
		t.Fatal(err)
	}
	deferredRecoveryRoot, err := emit.NewRoot(scope.Lookup("DeferredRecovery"))
	if err != nil {
		t.Fatal(err)
	}
	certificate := linkedProviderCertificate(t)
	options := providerNumberOptions(program.SourceDigest())
	options.StandardLibrary = certificate
	emission, err := emit.CompileWithOptions(
		program,
		[]emit.Root{
			copyRoot,
			zeroRoot,
			growRoot,
			putBigRoot,
			appendLittleRoot,
			mustProviderRoot(t, scope.Lookup("NativeUint16")),
			bigOrderRoot,
			pathFailureRoot,
			deferredRecoveryRoot,
			mustProviderRoot(t, scope.Lookup("FileWriter")),
			mustProviderRoot(t, scope.Lookup("DynamicStringer")),
			mustProviderRoot(t, scope.Lookup("ProviderReceivers")),
			mustProviderRoot(t, scope.Lookup("StoredProviderReceivers")),
			mustProviderRoot(t, scope.Lookup("MutexAddress")),
			mustProviderRoot(t, scope.Lookup("BuilderAddress")),
			mustProviderRoot(t, scope.Lookup("LocalBuilder")),
		},
		options,
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range emission.Files() {
		if file.Kind() == emit.TargetFileEnvironmentContract {
			t.Fatalf("linked provider retained ambient contract %q", file.OutputPath())
		}
	}
	assertProviderGrowCapabilityABI(t, emission)
	assertProviderRepresentationABI(t, emission)
	assertProviderInterfaceAdapterRecoveryABI(t, emission)
	assertProviderReceiverProjection(t, emission)
	workingDirectory := t.TempDir()
	artifacts := materializeArtifacts(t, emission, workingDirectory)
	waveThreeTypecheck(t, workingDirectory, artifacts.paths)
}

func assertProviderInterfaceAdapterRecoveryABI(
	t *testing.T,
	emission emit.ProgramEmission,
) {
	t.Helper()
	printed := materializeArtifacts(t, emission, t.TempDir()).printed
	for _, required := range []string{
		"BinaryBigEndianString(this.$go$value, $go$recovery)",
		"recovery_io.OsFileWrite(",
		"loadPointer<os.File>",
	} {
		if !strings.Contains(printed, required) {
			t.Fatalf("provider adapter lacks recovery facet %q:\n%s", required, printed)
		}
	}
	for _, forbidden := range []string{
		"File.Write(this.$go$value, $argument0, $go$recovery)",
	} {
		if strings.Contains(printed, forbidden) {
			t.Fatalf("provider adapter bypasses recovery facet with %q:\n%s", forbidden, printed)
		}
	}
}

func mustProviderRoot(t *testing.T, object types.Object) emit.Root {
	t.Helper()
	root, err := emit.NewRoot(object)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func assertProviderReceiverProjection(
	t *testing.T,
	emission emit.ProgramEmission,
) {
	t.Helper()
	printed := materializeArtifacts(t, emission, t.TempDir()).printed
	for _, stored := range []string{
		"sync__from_gostdlib.Mutex.Lock(",
		"strings__from_gostdlib.Builder.Len(",
		"strings__from_gostdlib.Builder.Grow(",
		"strings__from_gostdlib.Builder.WriteString(",
		"strings__from_gostdlib.Builder.WriteRune(",
		"strings__from_gostdlib.Builder.String(",
		"loadPointer<ProviderState>",
	} {
		if !strings.Contains(printed, stored) {
			t.Fatalf("stored provider receiver lacks %q:\n%s", stored, printed)
		}
	}
	for _, bypass := range []string{
		"GoPointer.",
		"await sync__from_gostdlib.Mutex.Lock(",
		"await strings__from_gostdlib.Builder.Len(",
		"SyncMutexOperations.$fromStorage(receiver",
		"StringsBuilderOperations.$fromStorage(receiver",
		"Builder.Grow(named_strings.StringsBuilderOperations.$copy(builder$storage)",
		"Builder.WriteString(named_strings.StringsBuilderOperations.$copy(builder$storage)",
		"Builder.WriteRune(named_strings.StringsBuilderOperations.$copy(builder$storage)",
		"Builder.String(named_strings.StringsBuilderOperations.$copy(builder$storage)",
	} {
		if strings.Contains(printed, bypass) {
			t.Fatalf("stored provider receiver bypasses projection with %q:\n%s", bypass, printed)
		}
	}
}

func TestProviderReceiverAlreadyInContractABIIsNotProjected(t *testing.T) {
	project := t.TempDir()
	writeProgramFile(
		t,
		filepath.Join(project, "go.mod"),
		"module example.com/providerreceiver\n\ngo 1.28\n",
	)
	writeProgramFile(t, filepath.Join(project, "source.go"), `package providerreceiver

import (
	"strings"
	"sync"
)

func Use(mutex *sync.Mutex, builder *strings.Builder) int {
	mutex.Lock()
	defer mutex.Unlock()
	return builder.Len()
}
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
	emission, err := emit.CompileWithOptions(
		program,
		[]emit.Root{mustProviderRoot(t, program.Roots()[0].Types().Scope().Lookup("Use"))},
		options,
	)
	if err != nil {
		t.Fatal(err)
	}
	printed := materializeArtifacts(t, emission, t.TempDir()).printed
	for _, direct := range []string{
		"Mutex.Lock(receiver === void 0 ? void 0 : loadPointer<sync__from_gostdlib.Mutex>(receiver))",
		"recovery_sync.SyncMutexUnlock(",
		"Builder.Len(receiver4 === void 0 ? void 0 : loadPointer<strings__from_gostdlib.Builder>(receiver4))",
	} {
		if !strings.Contains(printed, direct) {
			t.Fatalf("direct provider receiver lacks %q:\n%s", direct, printed)
		}
	}
	for _, projection := range []string{
		"SyncMutexOperations.$fromStorage",
		"StringsBuilderOperations.$fromStorage",
	} {
		if strings.Contains(printed, projection) {
			t.Fatalf(
				"direct provider receiver was needlessly projected by %q:\n%s",
				projection,
				printed,
			)
		}
	}
}

func assertProviderGrowCapabilityABI(
	t *testing.T,
	emission emit.ProgramEmission,
) {
	t.Helper()
	const concreteName = "Grow$SliceOf_Named_providercoverage$Cell$Named_providercoverage$Cell"
	var sourceCallFound bool
	var kernelCallFound bool
	for _, file := range emission.Files() {
		for _, statement := range file.SourceFile().Statements() {
			function, ok := statement.(tsgo.FunctionDeclaration)
			if !ok {
				continue
			}
			name := function.Name().Text()
			if name != "Grow" && name != concreteName {
				continue
			}
			body, ok := function.Body().(tsgo.Block)
			if !ok || len(body.Statements()) != 1 {
				t.Fatalf("%s body = %T", name, function.Body())
			}
			returned, ok := body.Statements()[0].(tsgo.ReturnStatement)
			if !ok {
				t.Fatalf("%s statement = %T", name, body.Statements()[0])
			}
			call, ok := returned.Expression().(tsgo.CallExpression)
			if !ok {
				t.Fatalf("%s return = %T", name, returned.Expression())
			}
			if name == "Grow" {
				if len(call.Arguments()) != 2 {
					t.Fatalf(
						"source Grow has %d arguments, want Go arity 2",
						len(call.Arguments()),
					)
				}
				callee, ok := call.Expression().(tsgo.Identifier)
				actualName := ""
				if ok {
					actualName = callee.Text()
				}
				if !ok || actualName != concreteName {
					t.Fatalf(
						"source Grow target = %T %q, want %q",
						call.Expression(),
						actualName,
						concreteName,
					)
				}
				sourceCallFound = true
				continue
			}
			if len(call.Arguments()) != 8 {
				t.Fatalf(
					"Grow kernel call has %d arguments, want 6 capabilities plus 2 source arguments",
					len(call.Arguments()),
				)
			}
			private := make(map[string]tsgo.FunctionDeclaration)
			for _, sibling := range file.SourceFile().Statements() {
				operation, ok := sibling.(tsgo.FunctionDeclaration)
				if ok && len(operation.Modifiers()) == 0 {
					private[operation.Name().Text()] = operation
				}
			}
			for index, arity := range []int{1, 1, 1, 1, 1, 0} {
				reference, ok := call.Arguments()[index].(tsgo.Identifier)
				if !ok {
					t.Fatalf("Grow capability %d = %T, want a private function reference", index, call.Arguments()[index])
				}
				operation := private[reference.Text()]
				if operation == nil || len(operation.Parameters()) != arity ||
					operation.Type() == nil || operation.Body() == nil {
					t.Fatalf("Grow capability %d lacks a typed private implementation of arity %d", index, arity)
				}
			}
			kernelCallFound = true
		}
	}
	if !sourceCallFound || !kernelCallFound {
		t.Fatalf(
			"linked provider Grow source/concrete calls = %t/%t",
			sourceCallFound,
			kernelCallFound,
		)
	}
}

func assertProviderRepresentationABI(
	t *testing.T,
	emission emit.ProgramEmission,
) {
	t.Helper()
	wanted := map[string]struct {
		state  string
		member string
	}{
		"PutBig":       {state: "BigEndian", member: "PutUint32"},
		"AppendLittle": {state: "LittleEndian", member: "AppendUint32"},
		"NativeUint16": {state: "NativeEndian", member: "Uint16"},
	}
	imports := make(map[string]bool)
	for _, file := range emission.Files() {
		for _, statement := range file.SourceFile().Statements() {
			if declaration, ok := statement.(tsgo.ImportDeclaration); ok {
				module, ok := declaration.ModuleSpecifier().(tsgo.StringLiteral)
				if ok {
					imports[module.Text()] = true
				}
				continue
			}
			function, ok := statement.(tsgo.FunctionDeclaration)
			if !ok {
				continue
			}
			expectation, selected := wanted[function.Name().Text()]
			if !selected {
				continue
			}
			call, captures := finalFunctionCall(t, function)
			member, ok := call.Expression().(tsgo.PropertyAccessExpression)
			if !ok || memberNameText(t, member.Name()) != expectation.member {
				t.Fatalf(
					"%s call target = %T %v",
					function.Name().Text(),
					call.Expression(),
					call.Expression(),
				)
			}
			if providerStateRead(t, member.Expression(), captures) != expectation.state {
				t.Fatalf(
					"%s receiver = %T %v",
					function.Name().Text(),
					member.Expression(),
					member.Expression(),
				)
			}
			delete(wanted, function.Name().Text())
		}
	}
	if len(wanted) != 0 {
		t.Fatalf("provider representation calls are absent: %v", wanted)
	}
	for _, module := range []string{
		"@gotots/gostdlib/encoding/binary.js",
		"@gotots/gostdlib/io/fs.js",
		"@gotots/gostdlib/internal/facets/named-encoding-binary.js",
		"@gotots/gostdlib/internal/facets/recovery-sync.js",
	} {
		if !imports[module] {
			t.Fatalf(
				"provider representation import %q is absent; imports: %v",
				module,
				imports,
			)
		}
	}
	if imports["@gotots/gostdlib/internal/facets/named-io-fs.js"] {
		t.Fatal("direct PathError construction retained the superseded private facade")
	}
}

func providerStateRead(
	t *testing.T,
	source tsgo.Expression,
	captures map[string]tsgo.Expression,
) string {
	t.Helper()
	switch selected := source.(type) {
	case tsgo.Identifier:
		captured, ok := captures[selected.Text()]
		if !ok {
			t.Fatalf("provider state capture %q is absent", selected.Text())
		}
		return providerStateRead(t, captured, captures)
	case tsgo.PropertyAccessExpression:
		return memberNameText(t, selected.Name())
	case tsgo.CallExpression:
		callee, ok := selected.Expression().(tsgo.PropertyAccessExpression)
		if !ok {
			t.Fatalf(
				"provider copy target = %T %v",
				selected.Expression(),
				selected.Expression(),
			)
		}
		operation := memberNameText(t, callee.Name())
		if operation != "$copy" && operation != "$fromStorage" ||
			len(selected.Arguments()) != 1 {
			t.Fatalf(
				"provider projection target member = %q, arguments = %d",
				operation,
				len(selected.Arguments()),
			)
		}
		return providerStateRead(t, selected.Arguments()[0], captures)
	default:
		t.Fatalf("provider state receiver = %T %v", source, source)
	}
	return ""
}

func memberNameText(t *testing.T, name tsgo.MemberName) string {
	t.Helper()
	identifier, ok := name.(tsgo.Identifier)
	if !ok {
		t.Fatalf("member name = %T", name)
	}
	return identifier.Text()
}

func finalFunctionCall(
	t *testing.T,
	function tsgo.FunctionDeclaration,
) (tsgo.CallExpression, map[string]tsgo.Expression) {
	t.Helper()
	body, ok := function.Body().(tsgo.Block)
	if !ok || len(body.Statements()) == 0 {
		t.Fatalf("%s body = %T", function.Name().Text(), function.Body())
	}
	captures := make(map[string]tsgo.Expression)
	for _, statement := range body.Statements()[:len(body.Statements())-1] {
		variables, ok := statement.(tsgo.VariableStatement)
		if !ok {
			t.Fatalf("%s pre-call statement = %T", function.Name().Text(), statement)
		}
		for _, declaration := range variables.DeclarationList().Declarations() {
			name, ok := declaration.Name().(tsgo.Identifier)
			if !ok || declaration.Initializer() == nil {
				t.Fatalf("%s capture = %T", function.Name().Text(), declaration.Name())
			}
			captures[name.Text()] = declaration.Initializer()
		}
	}
	var expression tsgo.Expression
	switch statement := body.Statements()[len(body.Statements())-1].(type) {
	case tsgo.ExpressionStatement:
		expression = statement.Expression()
	case tsgo.ReturnStatement:
		expression = statement.Expression()
	default:
		t.Fatalf("%s statement = %T", function.Name().Text(), statement)
	}
	call, ok := expression.(tsgo.CallExpression)
	if !ok {
		t.Fatalf("%s expression = %T", function.Name().Text(), expression)
	}
	return call, captures
}
