package structvalue_test

import "testing"

func TestStructArrayFieldCopy(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

type element struct { count int32 }
type packet struct {
	before int32
	left [2]element
	middle int32
	right [3]element
	after int32
}
type converted packet

func Run(seed int32) int32 {
	original := packet{before:seed + 2, middle:7, after:11}
	original.left[1].count = 5
	original.right[2].count = 9
	copied := original
	other := converted(original)
	original.left[1].count = 17
	copied.right[2].count = 23
	other.left[1].count = 29
	return copied.before + copied.left[1].count + other.middle +
		other.right[2].count + copied.after + original.right[2].count
}
`)
	compareValueSourceRun(t, project, emission)
}
