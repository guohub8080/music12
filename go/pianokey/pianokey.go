// Package pianokey — 钢琴键（pianoKeyId 0-11）一等公民抽象。
//
// pianoKeyId 不带八度：C4/C5/C3 的 pianoKeyId 都是 0。黑键有两个名字
// （C♯=D♭=1），符号层用单字母：白键 C D E F G A B，黑键 P Q X Y Z。
package pianokey

// 十二个钢琴键常量（P=C♯/D♭, Q=D♯/E♭, X=F♯/G♭, Y=G♯/A♭, Z=A♯/B♭）
const (
	C = 0
	P = 1
	D = 2
	Q = 3
	E = 4
	F = 5
	X = 6
	G = 7
	Y = 8
	A = 9
	Z = 10
	B = 11
)

// Symbols — 与 TS PianoKey.SYMBOLS 一致（哈希表键=符号字母）
var Symbols = [12]string{"C", "P", "D", "Q", "E", "F", "X", "G", "Y", "A", "Z", "B"}

// Symbol 返回钢琴键的单字母符号；id 越界 panic（TS 同为直接索引）。
func Symbol(id int) string { return Symbols[id] }

// IsBlack — 是否黑键（1,3,6,8,10 五个）。
func IsBlack(id int) bool {
	switch id {
	case P, Q, X, Y, Z:
		return true
	}
	return false
}

// FromPitchInt — pitchValue → (实际八度, pianoKeyId)（floor/mod 双射，支持负音高）。
// 注意这是「实际八度」：pv=47 → (3, 11) 即 B3；C♭0 的 pv=-1 → (-1, 11)。
func FromPitchInt(pv int) (octave int, id int) {
	id = ((pv % 12) + 12) % 12
	octave = (pv - id) / 12
	return octave, id
}

// MaskOf — pianoKeyId 集合 → 12 位掩码（bit i = 键 i）。哈希表键的数值形态。
func MaskOf(ids []int) uint16 {
	var m uint16
	for _, id := range ids {
		m |= 1 << uint(id)
	}
	return m
}
