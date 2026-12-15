package structvalue_test

import (
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func TestPromotedInterfaceDispatch(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

type reader interface { Read() int32 }
type stream interface { reader; Write(int32) }
type connection struct { stream }
type source int32
func (item source) Read() int32 { return int32(item) }
func (item source) Write(int32) {}
func through(input reader) int32 { return input.Read() }

var writes int32
type recorder int32
func (item recorder) Read() int32 { return int32(item) }
func (item recorder) Write(value int32) { writes = int32(item)+value }
func record(item connection) {
	defer item.Write(11)
	item.stream = source(40)
}
func Run(seed int32) int32 {
	item := connection{recorder(seed+3)}
	record(item)
	bound := item.Read
	call := connection.Read
	item.stream = source(seed+7)
	return writes + bound() + call(item) + item.Read() + through(item)
}`)
	compareValueSourceRun(t, project, emission)
}

func TestGenericAggregateGrowth(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

type row[Value any] struct { item Value }
type state struct { number int32 }
type collector struct{}

func (collector) add[Value any](input []Value) []row[Value] {
	var result []row[Value]
	for _, item := range input {
		result = append(result, row[Value]{item:item})
	}
	return result
}

func Run(seed int32) int32 {
	values := []state{{seed+7}, {seed+14}}
	saved := collector{}.add(values)
	values[0].number = -1
	scalars := collector{}.add([]int32{seed+21,seed})
	return saved[0].item.number + saved[1].item.number + scalars[0].item
}
`)
	compareValueSourceRun(t, project, emission)
}

func TestExpressionlessSwitchBreakScope(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

func Run(seed int32) int32 {
	var count int32
	switch {
	case seed >= 0:
		if seed > 0 { break }
		count = 10
	}
	for index := int32(0); index < 3; index++ {
		switch {
		case index == 1:
			break
		case index == 2:
			continue
		default:
			for { break }
			count += 3
		}
		count++
	}
	return count
}
`)
	compareValueSourceRun(t, project, emission)
}

func TestGenericPageIndex(t *testing.T) {
	_, emission := compileValueSourceProgram(t, `package valuesource

type page[Entry any] *[4]*Entry
func load[Entry any](values *[4]*Entry, index uint64) *Entry { return values[index] }
func selected[Values ~*[4]*int32](values Values, index uint64) *int32 { return values[index] }
func put[Entry any](values *[4]*Entry, item *Entry, index uint64) { values[index] = item }

func Run(item *int32, next func() uint64) bool {
	array := new([4]*int32)
	put(array, item, 3)
	return load(array, 3) == item && selected(page[int32](array), 3) == item && array[next()] == item
}
`)
	work := t.TempDir()
	paths, _ := materializeStructProgramWithGolden(t, work, emission, false)
	compileStructTypeScript(t, work, paths)
}

func TestNativeSwitchLiteralsAndReachedDynamicKeys(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

type Kind int16
const (
	start Kind = -1
	first Kind = 3 + iota
	second
	last
)
const plain int32 = 11
var visits int32
func next() Kind { visits++; return second }
func Run(seed int32) int32 {
	visits = 0
	which := Kind(seed) + first
	switch which {
	case start, first:
		seed += 11
	case next():
		seed++
	}
	switch which {
	case first:
		seed++
		fallthrough
	case next(), last:
		seed++
	}
	switch which+1 {
	case first, last:
		seed++
	case next():
		seed += 3
	}
	switch seed {
	case plain:
		seed++
	case 17:
		seed += 4
	}
	return seed + visits * 100
}
`)
	client, err := tsgo.StartClient(repositoryRoot(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	printed, err := client.PrintNode(structTargetSource(t, emission), tsgo.PrintOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"case -1:", "case 4:", "case 6:", "case 11:", "case 17:"} {
		if !strings.Contains(printed, key) {
			t.Errorf("missing native key %q", key)
		}
	}
	if strings.Count(printed, "case 4:") != 3 || strings.Count(printed, "case next():") != 3 || strings.Contains(printed, "$constant()") {
		t.Errorf("native dispatch invoked a constant thunk or lost a repeated key:\n%s", printed)
	}
	compareValueSourceRun(t, project, emission)
}

func TestSwitchCasesUseTheCheckedTagDomain(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

type code int32
const first code = 7

func Run(seed int32) int32 {
	var visits int32
	next := func() code { visits++; return first }
	var item any = first
	switch item {
	case int32(7), nil:
		return -1
	case next():
		seed += 2
	case next():
		return -2
	}
	switch 8 * 4 {
	case 32:
		seed += 3
	case 64:
		return -3
	}
	return seed + visits
}
`)
	compareValueSourceRun(t, project, emission)
}

func TestGenericConstantProjections(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

const base = 19
type count int32

func selectValue[T ~int32 | ~uint32](which int32) T {
	switch which {
	case 0:
		return 1
	case 1:
		return base
	case 2:
		return base+1
	case 3:
		return 0x14
	}
	return 0
}

func boolean[T ~bool]() T { return true }
func text[T ~string]() T { return "entry" }
func fraction[T ~float32 | ~float64]() T { return 0.2 }

func Run(seed int32) int32 {
	if !boolean[bool]() || text[string]() != "entry" || fraction[float32]() != 0.2 || fraction[float64]() != 0.2 {
		return -1
	}
	return int32(selectValue[count](seed)) + selectValue[int32](1) + int32(selectValue[uint32](2)) + selectValue[int32](3)
}
`)
	compareValueSourceRun(t, project, emission)
}

func TestGenericLayoutWithoutOperandEvaluation(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

import "unsafe"

type inner[T any] struct { first byte; payload T }
type outer[T any] struct { prefix int16; inner[T]; tag byte }

func bad[T any]() T { panic("evaluated") }

func layout[T any]() uintptr {
	return unsafe.Sizeof(bad[T]()) + unsafe.Alignof(bad[T]()) +
		unsafe.Offsetof(outer[T]{}.payload) + unsafe.Offsetof(outer[T]{}.tag)
}

func Run(seed int32) int32 {
	return int32(layout[uint32]()*100 + layout[int64]())
}
`)
	compareValueSourceRun(t, project, emission)
}
