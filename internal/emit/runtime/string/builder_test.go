package stringruntime_test

import (
	"errors"
	"testing"

	"github.com/tsoniclang/gotots/internal/emit/api"
	runtimeemission "github.com/tsoniclang/gotots/internal/emit/runtime"
	stringruntime "github.com/tsoniclang/gotots/internal/emit/runtime/string"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func TestBuildExactJoinsRequestedStringSymbols(t *testing.T) {
	definitions, err := runtimeemission.Build(
		tsgo.NewFactory(),
		api.RuntimeModuleString,
		[]api.RuntimeSymbol{
			api.RuntimeStringMax,
			api.RuntimeStringMin,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(definitions) != 2 ||
		definitions[0].Symbol() != api.RuntimeStringMax ||
		definitions[1].Symbol() != api.RuntimeStringMin {
		t.Fatalf("runtime definitions = %#v", definitions)
	}
	maximum, maximumOK := definitions[0].Statement().(tsgo.FunctionDeclaration)
	minimum, minimumOK := definitions[1].Statement().(tsgo.FunctionDeclaration)
	if !maximumOK ||
		maximum.Name().Text() != "goStringMax" ||
		!minimumOK ||
		minimum.Name().Text() != "goStringMin" {
		t.Fatalf("runtime statements = %T/%T", definitions[0].Statement(), definitions[1].Statement())
	}
}

func TestBuildEmitsOnlyTheDemandedStringDefinition(t *testing.T) {
	for _, symbol := range []api.RuntimeSymbol{
		api.RuntimeStringMax,
		api.RuntimeStringMin,
		api.RuntimeStringEncodeRune,
		api.RuntimeStringDecodeRune,
	} {
		t.Run(apiName(t, symbol), func(t *testing.T) {
			definitions, err := runtimeemission.Build(
				tsgo.NewFactory(),
				api.RuntimeModuleString,
				[]api.RuntimeSymbol{symbol},
			)
			if err != nil {
				t.Fatal(err)
			}
			if len(definitions) != 1 || definitions[0].Symbol() != symbol {
				t.Fatalf("runtime definitions = %#v, want only symbol %d", definitions, symbol)
			}
			function, ok := definitions[0].Statement().(tsgo.FunctionDeclaration)
			if !ok || function.Name().Text() != apiName(t, symbol) {
				t.Fatalf("runtime definition = %T, want %s", definitions[0].Statement(), apiName(t, symbol))
			}
		})
	}
}

func TestBuildRejectsNonStringSymbol(t *testing.T) {
	for _, symbols := range [][]api.RuntimeSymbol{
		nil,
		{api.RuntimeArray},
		{api.RuntimeStringMax, api.RuntimeStringMax},
	} {
		_, err := stringruntime.Build(
			tsgo.NewFactory(),
			symbols,
		)
		var buildError *stringruntime.BuildError
		if !errors.As(err, &buildError) {
			t.Fatalf("error = %#v, want string runtime build error", err)
		}
	}
}

func apiName(t *testing.T, symbol api.RuntimeSymbol) string {
	t.Helper()
	contract, err := api.RuntimeContract(symbol)
	if err != nil {
		t.Fatal(err)
	}
	return contract.ExportedName()
}
