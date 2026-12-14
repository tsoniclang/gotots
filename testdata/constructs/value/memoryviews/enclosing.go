package memoryviews

import "unsafe"

type Header struct{ Kind int }
type HeaderView Header
type Layer struct{ Header }
type Outer struct {
	Layer
	Size int
}
type zero struct{}
type Peer struct {
	zero
	Layer
	Other int
}

func recoverOuter[T any](header *Header) *T {
	return (*T)(unsafe.Pointer(header))
}

func (head *Header) Address() *Header { return head }

func EnclosingCrossed() bool {
	peer := &Peer{}
	head := &peer.Header
	if recoverOuter[Peer](head) != peer {
		return false
	}
	return recoverOuter[Outer](head) == nil
}

func EnclosingAlias() bool {
	first := Outer{Layer: Layer{Header: Header{Kind: 3}}, Size: 4}
	second := first
	head := first.Address()
	other := &second.Header
	if recoverOuter[Outer](head) != &first || recoverOuter[Outer](other) != &second {
		return false
	}
	first = Outer{Layer: Layer{Header: Header{Kind: 7}}, Size: 9}
	if head.Kind != 7 || other.Kind != 3 || recoverOuter[Outer](head) != &first {
		return false
	}
	layer := (*Layer)(unsafe.Pointer(head))
	outer := (*Outer)(unsafe.Pointer(layer))
	outer.Size++
	return layer == &first.Layer && outer == &first && first.Size == 10 && second.Size == 4
}

func EnclosingOperand() bool {
	peer := &Peer{Other: 2}
	head := &peer.Header
	calls := 0
	read := func() *HeaderView { calls++; return (*HeaderView)(head) }
	recovered := (*Peer)(unsafe.Pointer(read()))
	recovered.Other++
	return calls == 1 && recovered == peer && peer.Other == 3 && recoverOuter[Peer](nil) == nil
}
