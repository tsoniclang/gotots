package reflectvalue_test

import (
	"strings"
	"testing"
)

func TestReflectAggregateAllocationAndArrayLocations(t *testing.T) {
	source := `package reflectvalue

import (
	"fmt"
	"reflect"
)

type FileID int
type Span [2]FileID
type Entry struct { Start FileID }

func Build() string {
	root := reflect.New(reflect.TypeOf(Entry{})).Elem()
	root.Field(0).SetInt(3)
	fixed := reflect.New(reflect.TypeOf(Span{})).Elem()
	fixed.Index(0).Set(root.Field(0))
	fixed.Index(1).SetInt(7)
	item := fixed.Index(0)
	copy := reflect.ValueOf(fixed.Interface())
	item.Addr().Elem().SetInt(4)
	plain := reflect.New(reflect.TypeOf([2]int{})).Elem()
	plain.Index(0).SetInt(12)
	return fmt.Sprintf("%d %d %d %d %d %t %t %t %t %d",
		fixed.Len(), fixed.Cap(), item.Int(), fixed.Index(1).Int(), copy.Index(0).Int(),
		item.CanSet(), item.CanAddr(), copy.Index(0).CanSet(), copy.Index(0).CanAddr(), plain.Index(0).Int())
}
`
	verifyReflectCanonicalInspect(t, source, "Build", "reflectvalue",
		`console.log(Build());`,
		`package main

import fixture "example.com/reflectvalue"

func main() {
	if fixture.Build() != "2 2 4 7 3 true true false false 12" {
		panic("array location or copy mismatch")
	}
	println("ok")
}
`, func(artifacts renderedArtifacts) {
			check := func(registration string, operations ...string) {
				t.Helper()
				_, body, found := strings.Cut(artifacts.printed, registration)
				if !found {
					t.Fatalf("missing %s", registration)
				}
				body, _, _ = strings.Cut(body, "\nexport ")
				for _, operation := range operations {
					if !strings.Contains(body, operation) {
						t.Errorf("%s missing %s", registration, operation)
					}
				}
			}
			for _, name := range []string{"Array2Of_int", "Named_reflectvalue$Span"} {
				check("$registerValue($goReflectType$"+name+",", "index:", "goArrayLocation(instance)", "cloned:")
				check("$registerPointer($goReflectType$PointerTo_"+name+",", "newPointer:", "goSliceArrayPointer")
			}
			check("$registerPointer($goReflectType$PointerTo_Named_reflectvalue$Entry,", "newPointer:", "allocatePointer")
		})
}

// TestReflectConstructorsAndSetsMatchGo proves the constructor and scalar
// mutation family: Zero and New construction, PointerTo and SliceOf
// descriptor composition, Convert between scalar kinds, typed scalar Sets
// through addressable locations, SetZero, CanInt classification, and Addr
// round-tripping back to the located value.
func TestReflectConstructorsAndSetsCanonicalizeWithNativeEvidence(t *testing.T) {
	source := `package reflectvalue

import (
	"fmt"
	"reflect"
)

func Build() string {
	zero := reflect.Zero(reflect.TypeOf(int64(0)))
	fresh := reflect.New(reflect.TypeOf(""))
	fresh.Elem().SetString("built")
	var count int
	holder := reflect.ValueOf(&count).Elem()
	holder.SetInt(41)
	holder.SetZero()
	holder.SetInt(7)
	var ratio float64
	reflect.ValueOf(&ratio).Elem().SetFloat(2.5)
	var flag bool
	reflect.ValueOf(&flag).Elem().SetBool(true)
	var wide uint16
	reflect.ValueOf(&wide).Elem().SetUint(9)
	converted := reflect.ValueOf(int32(66)).Convert(reflect.TypeOf(int64(0)))
	text := reflect.ValueOf(65).Convert(reflect.TypeOf(""))
	pointerType := reflect.PointerTo(reflect.TypeOf(0))
	sliceType := reflect.SliceOf(reflect.TypeOf(0))
	address := holder.Addr()
	address.Elem().SetInt(12)
	return fmt.Sprintf(
		"%d %t %q %d %g %t %d %d %q %s %s %t %t %d %t",
		zero.Int(), zero.IsZero(),
		fresh.Elem().String(),
		count, ratio, flag, int(wide),
		converted.Int(), text.String(),
		pointerType.Kind().String(), sliceType.Kind().String(),
		holder.CanInt(), zero.CanInt(),
		count, text.CanInt(),
	)
}
`
	typescriptRunner := `const facts = Build();
console.log(facts);
`
	goRunner := `package main

import (
	"fmt"

	fixture "example.com/reflectvalue"
)

func main() {
	fmt.Println(fixture.Build())
}
`
	verifyReflectCanonical(
		t,
		source,
		"Build",
		"reflectvalue",
		typescriptRunner,
		goRunner,
	)
}
