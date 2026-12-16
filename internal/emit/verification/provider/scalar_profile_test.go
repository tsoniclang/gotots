package provider_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/emit"
	"github.com/tsoniclang/gotots/internal/load"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func TestSourceOwnedStandardPackages(t *testing.T) {
	for _, example := range []struct {
		name   string
		source string
		output string
	}{
		{"sort", sortInput, "sort ok\n"},
		{"provider-state", stateInput, "15 9 true\ntrue\n"},
		{"named-provider-state", namedStateInput, "true field\n"},
		{"dot-provider-state", dotStateInput, "42\n"},
		{"flags", flagInput, "alias ok\n"},
		{"conversions", conversionInput, "conversion ok\n"},
		{"errors", errorsInput, "false true true true 77\ntrue true true true chain\n22\ntrue true true\nfalse true\ntrue true\n"},
	} {
		t.Run(example.name, func(t *testing.T) {
			project := t.TempDir()
			writeProgramFile(t, filepath.Join(project, "go.mod"), "module example.com/source-standard\n\ngo 1.28\n")
			writeProgramFile(t, filepath.Join(project, "main.go"), example.source)
			command := exec.Command("go", "run", ".")
			command.Dir = project
			output, err := command.Output()
			if err != nil || string(output) != example.output {
				t.Fatalf("native control %q: %v", output, err)
			}
			program, err := load.Load(context.Background(), load.Request{
				Directory: project, Pattern: ".", BuildProfile: linkedProviderBuildProfile(t),
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, path := range []string{"sort", "flag", "strconv", "internal/strconv", "internal/stringslite"} {
				if pkg := program.PackageByPath(path); pkg != nil && (pkg.Kind() != load.PackageSource || program.EnvironmentForTypes(pkg.Types()) != nil) {
					t.Fatalf("%s is not exclusively source-owned", path)
				}
			}
			options := providerNumberOptions(program.SourceDigest())
			options.IntegerRepresentation = emit.IntegerRepresentationBigInt
			options.StandardLibrary = linkedProviderCertificate(t)
			root := mustProviderRoot(t, program.Roots()[0].Types().Scope().Lookup("main"))
			emission, err := emit.CompileWithOptions(program, []emit.Root{root}, options)
			if err != nil {
				t.Fatal(err)
			}
			directory := t.TempDir()
			artifacts := materializeArtifacts(t, emission, directory)
			waveThreeTypecheck(t, directory, artifacts.paths)
		})
	}
}

const stateInput = `package main
import ("fmt"; "runtime")
var saved = runtime.MemProfileRate
func main() {
	runtime.MemProfileRate = 0
	address := &runtime.MemProfileRate
	runtime.MemProfileRate++
	runtime.MemProfileRate += 8
	first := *address
	*address = 15
	runtime.MemProfileRate, first = first, runtime.MemProfileRate
	fmt.Println(first, *address, &runtime.MemProfileRate == address)
	runtime.MemProfileRate = saved
	fmt.Println(runtime.MemProfileRate == saved)
}`

const namedStateInput = `package main
import ("fmt"; "os/exec"; "time"; "reflect")
func main() {
	cmd := exec.Command("/bin/true")
	cmd.WaitDelay = time.Second
	wait := &cmd.WaitDelay
	*wait += time.Second
	field := reflect.TypeOf(struct{ Item int ` + "`json:\"field\"`" + ` }{}).Field(0)
	fmt.Println(cmd.WaitDelay == 2*time.Second, field.Tag.Get("json"))
}`

const dotStateInput = `package main
import ("fmt"; . "runtime")
func main(){
	MemProfileRate = 41
	address := &MemProfileRate
	MemProfileRate++
	fmt.Println(*address)
}`

const errorsInput = `package main
import ("errors";"fmt")
type problem struct { Code int }
func (p *problem) Error() string { return fmt.Sprint(p.Code) }
type chain struct { inner error }
func (c chain) Error() string {return "chain"}
func (c chain) Unwrap() error {return c.inner}
type other int
func (o other) Error() string {return "other"}
func (o other) As(target any) bool { if p,ok := target.(**problem);ok { *p=&problem{int(o)}; return true }; return false}
func match(err error, dest any) bool {return errors.As(err,dest)}
func main(){
 first, second:=&problem{12},&problem{22}
 var hit *problem
 fmt.Println(match(nil,nil), match(first,&hit), hit==first, match(other(77),&hit), hit.Code)
 joined:=errors.Join(nil,chain{first},nil,second)
 fmt.Println(errors.Join(nil,nil)==nil,errors.Is(joined,first),match(joined,&hit),hit==first,joined.Error())
 var found error
 fmt.Println(match(joined,&found),found==joined,errors.Unwrap(joined)==nil)
 var missed other
 fmt.Println(match(joined,&missed),missed==0)
 fmt.Println(match(fmt.Errorf("wrapped: %w",second),&hit),hit==second)
}`

const sortInput = `package main
import ("fmt"; "sort")
type row struct { key int; name string }
type rows []row
func (source rows) Len() int { return len(source) }
func (source rows) Less(left, right int) bool { return source[left].key < source[right].key }
func (source rows) Swap(left, right int) { source[left], source[right] = source[right], source[left] }
func main() {
	entries := rows{{2, "first"}, {1, "middle"}, {2, "last"}}
	sort.Stable(entries)
	if entries[0].name != "middle" || entries[1].name != "first" || entries[2].name != "last" { panic("order") }
	sort.Sort(entries)
	first := &entries[0].key
	var opaque any = entries
	sort.Slice(opaque, func(left, right int) bool { return entries[left].key > entries[right].key })
	if *first != 2 || entries[2].key != 1 { panic("location") }
	indices := []int{5, 2, 4, 3, 1}
	sort.Slice(indices, func(left, right int) bool { return indices[left] < indices[right] })
	if sort.Search(0, nil) != 0 || sort.Search(len(indices),func(index int) bool { return indices[index] >= 4 }) != 3 { panic("search") }
	if sort.Search(8, func(index int) bool { return index >= 5 }) != 5 || sort.Search(10,func(index int) bool {return false}) != 10 { panic("search bounds") }
	var empty []int
	sort.Slice(empty, nil)
	names := []string{"beta","alpha","gamma"}
	sort.Strings(names)
	if names[0] != "alpha" || names[1] != "beta" || names[2] != "gamma" { panic("strings") }
	fmt.Println("sort ok")
}`

const flagInput = `package main

import ("flag";"fmt")

func main() {
    flags := flag.NewFlagSet("provider", flag.ContinueOnError)
    var config struct {
        enabled bool
        tasks int
        label string
    }
    flags.BoolVar(&config.enabled, "enabled", false, "")
    flags.IntVar(&config.tasks, "tasks", 1, "")
    flags.StringVar(&config.label, "label", "", "")
    verbose := flags.Bool("verbose", false, "")
    name := flags.String("name", "default", "")
    usage := 0
    flags.Usage = func() { usage++ }
    if *name != "default" || config.tasks != 1 { panic("defaults") }
    target := flag.NewFlagSet("target", flag.ContinueOnError)
    *target = *flags
    if err := target.Parse([]string{"-enabled", "-tasks=4", "--label", "alias", "-verbose", "-name=value"}); err != nil { panic(err) }
    if !config.enabled || config.tasks != 4 || config.label != "alias" || !*verbose || *name != "value" { panic("assignment") }
    copied := *flags
    if err := copied.Parse([]string{"--name=copied"}); err != nil || *name != "copied" { panic("copy") }
    if err := flags.Parse([]string{"-missing"}); err == nil || err.Error() != "flag provided but not defined: -missing" { panic("unknown") }
    if err := flags.Parse([]string{"-verbose=maybe"}); err == nil || err.Error() != "invalid boolean value \"maybe\" for -verbose: parse error" || usage != 2 { panic("invalid") }
    defer func() {
        if recover() != "provider flag redefined: name" { panic("duplicate") }
        fmt.Println("alias ok")
    }()
    flags.String("name", "", "again")
}
`

const conversionInput = `package main

import (
    "errors"
    "fmt"
    "strconv"
)

func check(ok bool) {
    if !ok { panic("conversion failed") }
}

func invalidBase() {
    defer func() { check(recover() != nil) }()
    strconv.FormatInt(1, 1)
}

func main() {
    number, err := strconv.Atoi("-42")
    check(err == nil && number == -42)
    for text, expected := range map[string]int64{"0x_7f":127, "0_7":7} {
        value, err := strconv.ParseInt(text, 0, 8)
        check(err == nil && value == expected)
    }
    _, err = strconv.ParseInt("_1", 0, 8)
    check(err.(*strconv.NumError).Err == strconv.ErrSyntax)
    unsigned, err := strconv.ParseUint("1111", 2, 8)
    check(err == nil && unsigned == 15)
    signed, err := strconv.ParseInt("128", 10, 8)
    check(signed == 127 && err.(*strconv.NumError).Unwrap() == strconv.ErrRange)
    _, err = strconv.ParseUint("-1", 10, 64)
    check(err != nil)
    check(strconv.FormatInt(-255,16) == "-ff" && strconv.FormatUint(255,16) == "ff" && strconv.Itoa(1234) == "1234")
    invalidBase()
    prefix := []byte{'X'}
    check(string(strconv.AppendBool(prefix,true)) == "Xtrue")
    check(string(strconv.AppendInt(prefix,-255,16)) == "X-ff")
    check(string(strconv.AppendUint(prefix,255,16)) == "Xff")
    for _, example := range []struct{value float64; form byte; precision, bits int; want string}{
        {1.25,'g',-1,64,"X1.25"}, {1.2,'g',-1,32,"X1.2"},
        {1e6,'g',-1,64,"X1e+06"}, {1e-5,'g',-1,64,"X1e-05"},
        {3.1415926535,'E',-1,32,"X3.1415927E+00"}, {1.005,'f',2,64,"X1.00"},
        {1.5,'x',-1,64,"X0x1.8p+00"},
    } {
        check(string(strconv.AppendFloat(prefix,example.value,example.form,example.precision,example.bits)) == example.want)
    }
    for text, expected := range map[string]float64{"1_2.5e1":125, "0x1.8p+1":3} {
        value, err := strconv.ParseFloat(text,64)
        check(err == nil && value == expected)
    }
    value, err := strconv.ParseFloat("1.5",0)
    check(err == nil && value == 1.5)
    value, err = strconv.ParseFloat("NaN",64)
    check(err == nil && value != value)
    value, err = strconv.ParseFloat("1e999",64)
    check(value > 0 && value == value*2 && err.(*strconv.NumError).Unwrap() == strconv.ErrRange)
    check(errors.Unwrap(err) == strconv.ErrRange && errors.Unwrap(strconv.ErrRange) == nil)
    _, err = strconv.ParseFloat("1.2.3",64)
    check(err != nil)
    check(strconv.Quote("a\n\t\"b") == "\"a\\n\\t\\\"b\"")
    check(strconv.QuoteRune(39) == "'\\''" && strconv.QuoteRune('é') == "'é'")
    unquoted, err := strconv.Unquote("\"a\\x00\\u00e9\"")
    check(err == nil && unquoted == "a\x00é")
    unquoted, err = strconv.Unquote("\x60a\r\nb\x60")
    check(err == nil && unquoted == "a\nb")
    _, err = strconv.Unquote("\"\\x0\"")
    check(err == strconv.ErrSyntax)
    check(string(strconv.AppendQuote(prefix, "A\n")) == "X\"A\\n\"")
    fmt.Println("conversion ok")
}
`

func TestLinkedProviderUntypedConstantsKeepContextualProjections(t *testing.T) {
	project := t.TempDir()
	writeProgramFile(
		t,
		filepath.Join(project, "go.mod"),
		"module example.com/providerconstants\n\ngo 1.28\n",
	)
	writeProgramFile(t, filepath.Join(project, "source.go"), `package providerconstants

import "math"

func MaximumInteger() int64 { return math.MaxInt64 }
func MaximumUnsigned() uint64 { return math.MaxUint64 }
func MaximumFloat() float64 { return math.MaxFloat64 }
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
	var roots []emit.Root
	for _, name := range []string{"MaximumInteger", "MaximumUnsigned", "MaximumFloat"} {
		root, rootErr := emit.NewRoot(scope.Lookup(name))
		if rootErr != nil {
			t.Fatal(rootErr)
		}
		roots = append(roots, root)
	}
	options := providerNumberOptions(program.SourceDigest())
	options.IntegerRepresentation = emit.IntegerRepresentationBigInt
	options.StandardLibrary = linkedProviderCertificate(t)
	emission, err := emit.CompileWithOptions(program, roots, options)
	if err != nil {
		t.Fatal(err)
	}

	projectionFiles := 0
	seenInteger := false
	seenUnsigned := false
	seenFloat := false
	for _, file := range emission.Files() {
		switch file.Kind() {
		case emit.TargetFileEnvironmentContract:
			t.Fatalf("linked constants retained ambient contract %q", file.OutputPath())
		case emit.TargetFileStandardLibraryConstantProjection:
			projectionFiles++
			for _, statement := range file.SourceFile().Statements() {
				variable, ok := statement.(tsgo.VariableStatement)
				if !ok {
					continue
				}
				for _, declaration := range variable.DeclarationList().Declarations() {
					name := declaration.Name().(tsgo.Identifier).Text()
					switch name {
					case "MaxInt64$int64":
						literal, ok := declaration.Initializer().(tsgo.BigIntLiteral)
						seenInteger = ok && literal.Text() == "9223372036854775807n"
					case "MaxUint64$uint64":
						literal, ok := declaration.Initializer().(tsgo.BigIntLiteral)
						seenUnsigned = ok && literal.Text() == "18446744073709551615n"
					case "MaxFloat64$float64":
						literal, ok := declaration.Initializer().(tsgo.NumericLiteral)
						seenFloat = ok && literal.Text() == "1.7976931348623157e+308"
					}
				}
			}
		}
	}
	workingDirectory := t.TempDir()
	artifacts := materializeArtifacts(t, emission, workingDirectory)
	if projectionFiles != 1 || !seenInteger || !seenUnsigned || !seenFloat {
		t.Fatalf(
			"provider projections = files %d, integer %t, unsigned %t, float %t:\n%s",
			projectionFiles,
			seenInteger,
			seenUnsigned,
			seenFloat,
			artifacts.printed,
		)
	}
	if strings.Contains(artifacts.printed, "export declare const Max") {
		t.Fatalf("provider projection retained ambient declarations:\n%s", artifacts.printed)
	}
	waveThreeTypecheck(t, workingDirectory, artifacts.paths)
}

func TestProviderBoundaryTypechecksAllIntegerProfiles(t *testing.T) {
	project := t.TempDir()
	writeProgramFile(
		t,
		filepath.Join(project, "go.mod"),
		"module example.com/providerprofiles\n\ngo 1.28\n",
	)
	writeProgramFile(t, filepath.Join(project, "source.go"), `package providerprofiles

import (
	"io/fs"
	"slices"
	"time"
)

type Cell struct{ Value int }

func Grow(values []Cell, count int) []Cell {
	return slices.Grow(values, count)
}

func GenericGrow[T any](values []T, count int) []T {
	return slices.Grow(values, count)
}

func SortValues[T any](values []T, compare func(T, T) int) {
	slices.SortFunc(values, compare)
}

func Walk(
	callback fs.WalkDirFunc,
	path string,
	entry fs.DirEntry,
	failure error,
) error {
	return callback(path, entry, failure)
}

func DurationMath(value time.Duration) time.Duration {
	value += time.Second
	return -value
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
	var roots []emit.Root
	for _, name := range []string{
		"Grow",
		"GenericGrow",
		"SortValues",
		"Walk",
		"DurationMath",
	} {
		roots = append(roots, mustProviderRoot(t, scope.Lookup(name)))
	}
	certificate := linkedProviderCertificate(t)
	profiles := []struct {
		name           string
		representation emit.IntegerRepresentation
		conversion     bool
	}{
		{name: "number", representation: emit.IntegerRepresentationNumber, conversion: true},
		{name: "fixed64-bigint", representation: emit.IntegerRepresentationFixed64BigInt, conversion: true},
		{name: "bigint", representation: emit.IntegerRepresentationBigInt},
	}
	for _, profile := range profiles {
		t.Run(profile.name, func(t *testing.T) {
			options := providerNumberOptions(program.SourceDigest())
			options.IntegerRepresentation = profile.representation
			options.StandardLibrary = certificate
			emission, err := emit.CompileWithOptions(program, roots, options)
			if err != nil {
				t.Fatal(err)
			}
			workingDirectory := t.TempDir()
			artifacts := materializeArtifacts(t, emission, workingDirectory)
			waveThreeTypecheck(t, workingDirectory, artifacts.paths)
			hasConversion := strings.Contains(
				artifacts.printed,
				"goNumberToBigInt",
			)
			if hasConversion != profile.conversion {
				t.Fatalf(
					"provider scalar conversion present = %t, want %t",
					hasConversion,
					profile.conversion,
				)
			}
		})
	}
}
