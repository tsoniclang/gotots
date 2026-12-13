package structvalue_test

import "testing"

func TestConstraintMethodResults(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

type counter struct { count []int32 }
func (value counter) Add(delta int32) { value.count[0] += delta }
func (value counter) Current() int32 { return value.count[0] }
func (value counter) Next() (int32, bool) {
	value.count[0]++
	return value.count[0], true
}

func use[Source interface {
	Add(int32)
	Current() int32
	Next() (int32, bool)
}](source Source) int32 {
	source.Add(8)
	current := source.Current()
	next, ok := source.Next()
	if !ok { return -1 }
	return current + next
}

func Run(seed int32) int32 {
	value := counter{count: []int32{seed}}
	result := use(value)
	return result + value.count[0]
}
`)
	compareValueSourceRun(t, project, emission)
}
