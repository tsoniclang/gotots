package structvalue_test

import "testing"

func TestMethodInstanceValueReceiver(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

type box[Item any] struct { item Item }
type envelope struct { box[int32]; other [2]int32 }

func (value box[Item]) project[Result any](convert func(Item) Result) Result {
	return convert(value.item)
}

func (value box[Item]) first[Result, Extra any](result Result, extra Extra) Result {
	return result
}

func Run(seed int32) int32 {
	value := envelope{box: box[int32]{item: seed+7}}
	isSeven := func(item int32) bool { return item == 7 }
	read := value.project[bool]
	var inferred func(func(int32) bool) bool = value.project
	expr := envelope.project[bool]
	var fromContext func(envelope, func(int32) bool) bool = envelope.project
	value.item = 3
	value.other[1] = 10
	if !read(isSeven) || !inferred(isSeven) || expr(value, isSeven) || fromContext(value, isSeven) || value.project(isSeven) {
		return -1
	}
	multi := value.first[int32, bool]
	return multi(value.other[1], true) + value.first[int32](13, false) +
		value.project[int32](func(item int32) int32 { return item })
}
`)
	compareValueSourceRun(t, project, emission)
}

func TestMethodInstanceOrdinaryReceiver(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

type state struct { amount int32 }

func (value state) read[Result any](convert func(int32) Result) Result {
	return convert(value.amount)
}

func Run(seed int32) int32 {
	value := state{amount: seed+7}
	read := value.read[int32]
	value.amount = 3
	id := func(item int32) int32 { return item }
	return read(id)*100 + state.read[int32](value, id)*10 + value.read(id)
}
`)
	compareValueSourceRun(t, project, emission)
}

func TestMethodInstancePointerReceiver(t *testing.T) {
	_, emission := compileValueSourceProgram(t, `package valuesource

type parser struct { count int32 }

func (receiver *parser) run[Result any](next func() Result) Result {
	receiver.count++
	return next()
}

func Run(seed int32) int32 {
	var owner parser
	read := func() int32 { return owner.count+seed }
	defer owner.run[int32](read)
	return owner.run(read)
}
`)
	work := t.TempDir()
	paths, _ := materializeStructProgramWithGolden(t, work, emission, false)
	compileStructTypeScript(t, work, paths)
}
