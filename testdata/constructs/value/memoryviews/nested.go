package memoryviews

import "unsafe"

type cell struct{ Name string }
type pair struct{ Left, Right cell }
type table struct{ First, Second pair }
type overlay table

func NestedRecordLocations() bool {
	original := table{pair{cell{"a"}, cell{"b"}}, pair{cell{"c"}, cell{"d"}}}
	held := &original.First.Left.Name
	projected := (*overlay)(unsafe.Pointer(&original))
	projected.Second.Left.Name = "z"
	if original.Second.Left.Name != "z" || *held != "a" {
		return false
	}
	projected.First = pair{cell{"x"}, cell{"y"}}
	original.Second.Right.Name = "r"
	return *held == "x" && original.First.Right.Name == "y" &&
		projected.Second.Left.Name == "z" && projected.Second.Right.Name == "r"
}
