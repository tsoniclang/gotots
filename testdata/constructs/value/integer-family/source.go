package integerfamily

func Int8(left, right int8) int8 {
	var zero int8
	copy := left
	if copy == zero {
		return 1
	}
	return copy + right
}

func Int16(left, right int16) int16 {
	return left - right
}

func Int32(left, right int32) int32 {
	return left * right
}

func Int64(left, right int64) int64 {
	return left + right
}

func Uint8(left, right uint8) uint8 {
	return left + right
}

func Uint16(left, right uint16) uint16 {
	return left - right
}

func Uint32(left, right uint32) uint32 {
	return left * right
}

func Uint64(left, right uint64) uint64 {
	return left + right
}

func NativeInt(value int) int {
	return value + 1
}

func NativeUint(value uint) uint {
	return value + 1
}

func PointerUint(value uintptr) uintptr {
	return value + 1
}

func Byte(value byte) byte {
	return value + 1
}

func Rune(value rune) rune {
	return value + 1
}

func ConstantConversion() uint16 {
	return uint16(65535)
}

func NumberBits8(left, right int8) (int8, int8, int8, int8) {
	return left & right, left | right, left ^ right, left &^ right
}

func NumberBits16(left, right uint16) (uint16, uint16, uint16, uint16) {
	return left & right, left | right, left ^ right, left &^ right
}

func NumberBits32(left, right uint32) (uint32, uint32, uint32, uint32) {
	return left & right, left | right, left ^ right, left &^ right
}

func NumberShifts(value int32) (int32, int32) {
	return value << 3, value >> 2
}

func NumberUnsignedShift(value uint32) (uint32, uint32) {
	return value << 1, value >> 3
}

func NumberVariableShift(value int32, count uint8) (int32, int32) {
	return value << count, value >> count
}

func NumberVariableSignedShift(value int32, count int32) int32 {
	return value << count
}

func NumberVariableUnsignedShift(value uint32, count uint8) (uint32, uint32) {
	return value << count, value >> count
}

type DefinedShiftCount uint8

type NarrowCounter int8

func DefinedShift(value int64, count DefinedShiftCount) (int64, int64) {
	return value << count, value >> count
}

func NumberUnary(value int32) (int32, int32, int32) {
	return +value, -value, ^value
}

func NumberUnaryUint(value uint32) uint32 {
	return ^value
}

func NumberWideBits(left, right int64) (int64, int64, int64, int64) {
	return left & right, left | right, left ^ right, left &^ right
}

func NumberWideShifts(value int64) (int64, int64) {
	return value << 3, value >> 2
}

func NumberWideUnary(value int) int {
	return ^value
}

func UntypedBooleanNot(left int32, right int32) bool {
	return !(left <= right && right <= 10)
}

func UnsignedComplement8(value uint8) uint8 {
	return ^value
}

func BigSigned(left, right int64) (int64, int64, int64, int64, int64, int64) {
	return left / right, left % right, left & right, left | right, left ^ right, left &^ right
}

func BigUnsigned(left, right uint64) (uint64, uint64, uint64, uint64) {
	return left / right, left % right, left & right, left ^ right
}

func BigShifts(value int64) (int64, int64) {
	return value << 2, value >> 3
}

func BigVariableShift(value int64, count uint8) (int64, int64) {
	return value << count, value >> count
}

func BigVariableSignedShift(value int64, count int32) int64 {
	return value << count
}

func BigVariableUnsignedShift(value uint64, count uint8) (uint64, uint64) {
	return value << count, value >> count
}

func BigUnary(value int64) (int64, int64, int64) {
	return +value, -value, ^value
}

func WidenSigned(value int8) int64 {
	return int64(value)
}

func WidenUnsigned(value uint32) int64 {
	return int64(value)
}

func CompareSigned(left, right int32) (bool, bool, bool, bool, bool, bool) {
	return left == right,
		left != right,
		left < right,
		left <= right,
		left > right,
		left >= right
}

func CompareUnsigned(left, right uint64) (bool, bool, bool, bool, bool, bool) {
	return left == right,
		left != right,
		left < right,
		left <= right,
		left > right,
		left >= right
}

type WideIndex uint64
type WideOffset int64

func (index WideIndex) Advance() WideIndex { return index + 1 }

func (offset WideOffset) Negate() WideOffset { return -offset }

func DefinedWide(unsigned uint64, signed int64) (uint64, int64, int64, int64) {
	index := WideIndex(unsigned)
	offset := WideOffset(signed)
	entries := map[WideIndex]WideOffset{index: offset, index - 1: offset + 1}
	index = index.Advance()
	return uint64(index), int64(offset.Negate()), int64(entries[index-1]), int64(entries[index-2])
}

func BigOverflowBinary(unsigned uint64, signed int64) (uint64, uint64, uint64, int64, int64, int64) {
	return unsigned + 1,
		unsigned * 3,
		unsigned << 1,
		signed - 1,
		-signed,
		signed / -1
}

func BigOverflowUpdate(value uint64) (uint64, uint64, uint64) {
	value += 1
	added := value
	value *= 3
	multiplied := value
	value++
	return added, multiplied, value
}

func NarrowOverflowBinary(maxSigned, minSigned int32, maxUnsigned uint32, maxSigned16 int16, maxUnsigned16 uint16, maxSmall int8, maxUnsigned8 uint8) (int32, int32, uint32, int16, uint16, int8, uint8, int32, uint32, int32, int8, int32) {
	return maxSigned + 1,
		minSigned - 1,
		maxUnsigned + 1,
		maxSigned16 + 1,
		maxUnsigned16 + 1,
		maxSmall + 1,
		maxUnsigned8 + 1,
		maxSigned * maxSigned,
		maxUnsigned * maxUnsigned,
		-minSigned,
		maxSmall << 1,
		minSigned / -1
}

func NarrowOverflowUpdate(maxSigned int32, maxUnsigned uint32, maxSmall int8, minCounter NarrowCounter) (int32, uint32, int8, NarrowCounter) {
	maxSigned++
	maxUnsigned += 1
	maxSmall *= 2
	minCounter--
	return maxSigned, maxUnsigned, maxSmall, minCounter
}

func WideHash(value string) uint64 {
	hash := uint64(14695981039346656037)
	for index := 0; index < len(value); index++ {
		hash ^= uint64(value[index])
		hash *= 1099511628211
	}
	return hash
}
