package tsgo

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

func TestEncoderMatchesPinnedUpstreamEncoder(t *testing.T) {
	sourceFile := representativeSourceFile()
	actual, err := EncodeSourceFile(sourceFile)
	if err != nil {
		t.Fatal(err)
	}
	expected := encodeWithPinnedUpstream(t)
	if !bytes.Equal(actual, expected) {
		offset := firstDifference(actual, expected)
		t.Fatalf(
			"encoded bytes differ at %d (Go=%d bytes, upstream=%d bytes)\nGo: % x\nupstream: % x",
			offset,
			len(actual),
			len(expected),
			window(actual, offset),
			window(expected, offset),
		)
	}
}

func TestEncoderMatchesPinnedDefaultClauseAbsentExpression(t *testing.T) {
	factory := NewFactory()
	clause := factory.DefaultClause(
		[]Statement{factory.BreakStatement(nil)},
	)
	actual, err := EncodeNode(clause)
	if err != nil {
		t.Fatal(err)
	}
	expected := encodeWithPinnedScript(t, `
const clause = factory.createDefaultClause(
    [factory.createBreakStatement(undefined)],
);
process.stdout.write(Buffer.from(encodeNode(clause)).toString("base64"));
`)
	if !bytes.Equal(actual, expected) {
		offset := firstDifference(actual, expected)
		t.Fatalf(
			"default-clause bytes differ at %d (Go=%d bytes, upstream=%d bytes)",
			offset,
			len(actual),
			len(expected),
		)
	}
}

func TestEncoderRejectsAbsentRequiredChild(t *testing.T) {
	factory := NewFactory()
	declaration := factory.VariableDeclaration(nil, nil, nil, factory.NumericLiteral("1", TokenFlagsNone))
	_, err := EncodeNode(declaration)
	var encodeError *EncodeError
	if !errors.As(err, &encodeError) {
		t.Fatalf("error = %v, want EncodeError", err)
	}
	if encodeError.Field != "name" && encodeError.Field != "Name" {
		t.Fatalf("field = %q, want Name", encodeError.Field)
	}
}

func TestEncoderRejectsMissingSourcePath(t *testing.T) {
	factory := NewFactory()
	_, err := EncodeSourceFile(factory.SourceFile(nil, factory.EndOfFile(), SourceFileData{}))
	var encodeError *EncodeError
	if !errors.As(err, &encodeError) {
		t.Fatalf("error = %v, want EncodeError", err)
	}
	if encodeError.Field != "FileName" {
		t.Fatalf("field = %q, want FileName", encodeError.Field)
	}
}

func TestEncodedNodeRecordCountRequiresCurrentDetachedTable(t *testing.T) {
	encoded, err := EncodeNode(NewFactory().Identifier("item"))
	if err != nil {
		t.Fatal(err)
	}
	if count, err := EncodedNodeRecordCount(encoded); err != nil || count != 2 {
		t.Fatalf("record count = %d, error = %v, want sentinel and identifier", count, err)
	}
	previous := bytes.Clone(encoded)
	previous[headerOffsetMetadata+3] = protocolVersion - 1
	bound := bytes.Clone(encoded)
	bound[headerOffsetBinderData] = 1
	for _, invalid := range [][]byte{previous, bound, encoded[:headerSize-1], encoded[:len(encoded)-1]} {
		if _, err := EncodedNodeRecordCount(invalid); err == nil {
			t.Fatal("accepted invalid node table")
		}
	}
}

func TestEncodedSyntaxNodeCountExcludesProtocolNodeLists(t *testing.T) {
	factory := NewFactory()
	identifierCount, err := EncodedSyntaxNodeCount(factory.Identifier("value"))
	if err != nil {
		t.Fatal(err)
	}
	if identifierCount != 1 {
		t.Fatalf("identifier syntax nodes = %d, want one", identifierCount)
	}
	fileCount, err := EncodedSyntaxNodeCount(representativeSourceFile())
	if err != nil {
		t.Fatal(err)
	}
	if fileCount != 12 {
		t.Fatalf("representative source syntax nodes = %d, want 12", fileCount)
	}
}

func representativeSourceFile() SourceFile {
	factory := NewFactory()
	filePath, err := NewPath("/answer.ts")
	if err != nil {
		panic(err)
	}
	name := factory.Identifier("answer")
	declaration := factory.VariableDeclaration(
		name,
		nil,
		nil,
		factory.NumericLiteral("42", TokenFlagsNone),
	)
	declarations := factory.VariableDeclarationList(
		[]VariableDeclaration{declaration},
		NodeFlagsLet,
	)
	assignment := factory.BinaryExpression(
		nil,
		factory.Identifier("answer"),
		nil,
		factory.EqualsToken(),
		factory.NumericLiteral("43", TokenFlagsNone),
	)
	return factory.SourceFile(
		[]Statement{
			factory.VariableStatement(nil, declarations),
			factory.ExpressionStatement(assignment),
		},
		factory.EndOfFile(),
		SourceFileData{
			FileName:        filePath,
			Path:            filePath,
			LanguageVariant: LanguageVariantStandard,
			ScriptKind:      ScriptKindTS,
		},
	)
}

func encodeWithPinnedUpstream(t *testing.T) []byte {
	t.Helper()
	return encodeWithPinnedScript(t, `
const declaration = factory.createVariableDeclaration(
    factory.createIdentifier("answer"),
    undefined,
    undefined,
    factory.createNumericLiteral("42", 0),
);
const declarations = factory.createVariableDeclarationList([declaration], 1);
const assignment = factory.createBinaryExpression(
    undefined,
    factory.createIdentifier("answer"),
    undefined,
    factory.createToken(SyntaxKind.EqualsToken),
    factory.createNumericLiteral("43", 0),
);
const sourceFile = factory.createSourceFile(
    [
        factory.createVariableStatement(undefined, declarations),
        factory.createExpressionStatement(assignment),
    ],
    factory.createToken(SyntaxKind.EndOfFile),
    "",
    "/answer.ts",
    "/answer.ts",
);
Object.defineProperty(sourceFile, "languageVariant", { value: 0 });
Object.defineProperty(sourceFile, "scriptKind", { value: 3 });
process.stdout.write(Buffer.from(encodeSourceFile(sourceFile)).toString("base64"));
`)
}

func encodeWithPinnedScript(t *testing.T, body string) []byte {
	t.Helper()
	contract, err := VerifyPinnedContract(schemaDirectory())
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(pinnedRepository(t, contract), "packages", "typescript", "src")
	moduleURL := (&url.URL{Scheme: "file", Path: filepath.ToSlash(directory)}).String()
	factoryURL := strconv.Quote(moduleURL + "/ast/factory.generated.ts")
	astURL := strconv.Quote(moduleURL + "/ast/index.ts")
	encoderURL := strconv.Quote(moduleURL + "/api/node/encoder.ts")
	script := fmt.Sprintf(`
import * as factory from %s;
import { SyntaxKind } from %s;
import { encodeNode, encodeSourceFile } from %s;
%s
`, factoryURL, astURL, encoderURL, body)
	node := exec.Command(
		"node",
		"--experimental-strip-types",
		"--no-warnings",
		"--input-type=module",
		"-e",
		script,
	)
	encoded, err := node.CombinedOutput()
	if err != nil {
		t.Fatalf("upstream encoder: %v\n%s", err, encoded)
	}
	result, err := base64.StdEncoding.DecodeString(string(encoded))
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func firstDifference(left []byte, right []byte) int {
	length := min(len(left), len(right))
	for index := range length {
		if left[index] != right[index] {
			return index
		}
	}
	return length
}

func window(data []byte, offset int) []byte {
	start := max(0, offset-16)
	end := min(len(data), offset+32)
	return data[start:end]
}
