// Package keymask — 12 位键集掩码工具（bit i = pianoKeyId i），与 typescript/common/keyMask 对齐。
package keymask

import (
	"sort"

	"github.com/guohub8080/music12/go/v5/data"
)

// KeyMaskFromIds — pianoKeyIds → 掩码（自动去重；负值会被 mod 12 归一）
func KeyMaskFromIds(ids []int) uint16 {
	var mask uint16
	for _, id := range ids {
		mask |= 1 << uint(((id%12)+12)%12)
	}
	return mask
}

// IdsFromKeyMask — 掩码 → 升序 pianoKeyIds
func IdsFromKeyMask(mask uint16) []int {
	ids := []int{}
	for bitIndex := 0; bitIndex < 12; bitIndex++ {
		if mask&(1<<uint(bitIndex)) != 0 {
			ids = append(ids, bitIndex)
		}
	}
	return ids
}

// Rotate — 循环移位（低 12 位内）
func Rotate(mask uint16, shift int) uint16 {
	shift = ((shift % 12) + 12) % 12
	return uint16((mask<<uint(shift) | mask>>uint(12-shift))) & 0xFFF
}

// IsSubsetOf — sub 的每个键都在 sup 中
func IsSubsetOf(sub, sup uint16) bool { return sub&^sup == 0 }

// Popcount — 置位数
func Popcount(mask uint16) int {
	count := 0
	for mask != 0 {
		mask &= mask - 1
		count++
	}
	return count
}

// CanonicalForm — 12 次循环移位中的最小值（旋转不变身份）
func CanonicalForm(mask uint16) uint16 {
	best := mask
	for bitIndex := 1; bitIndex < 12; bitIndex++ {
		if rotated := Rotate(mask, bitIndex); rotated < best {
			best = rotated
		}
	}
	return best
}

// MaskDistance — 对称差置位数
func MaskDistance(left, right uint16) int { return Popcount(left ^ right) }

// InvertMask — 倒影（bit i → bit 12-i；bit 0 不动）
func InvertMask(mask uint16) uint16 {
	var inv uint16
	for bitIndex := 0; bitIndex < 12; bitIndex++ {
		if mask&(1<<uint(bitIndex)) != 0 {
			inv |= 1 << uint((12-bitIndex)%12)
		}
	}
	return inv
}

// PrimeFormMask — min(canonical(m), canonical(invert(m)))：集合论 prime form 掩码
func PrimeFormMask(mask uint16) uint16 {
	canonical, inverted := CanonicalForm(mask), CanonicalForm(InvertMask(mask))
	if inverted < canonical {
		return inverted
	}
	return canonical
}

// FormulaPattern — 公式根归一化掩码（根音移回 0）
type FormulaPattern struct {
	FormulaId string
	Mask      uint16
}

// FormulaPatterns — 97 公式的根归一化 mask（公式表序）
func FormulaPatterns() []FormulaPattern {
	out := make([]FormulaPattern, 0, len(data.ChordFormulas))
	for _, f := range data.ChordFormulas {
		ids := []int{0}
		for _, s := range f.SemitonesList {
			ids = append(ids, ((s%12)+12)%12)
		}
		out = append(out, FormulaPattern{f.Id, KeyMaskFromIds(ids)})
	}
	return out
}

// PatternIndex — mask → 公式 id 列表
func PatternIndex() map[uint16][]string {
	idx := map[uint16][]string{}
	for _, p := range FormulaPatterns() {
		idx[p.Mask] = append(idx[p.Mask], p.FormulaId)
	}
	return idx
}

// TransposeFamily — 对 12 个移位查 PatternIndex；命中则返回公式 id 与还原根音 (12-k)%12
func TransposeFamily(m uint16) (formulaIds []string, root int, ok bool) {
	idx := PatternIndex()
	for shift := 0; shift < 12; shift++ {
		if ids, hit := idx[Rotate(m, shift)]; hit {
			return ids, ((12 - shift) % 12), true
		}
	}
	return nil, 0, false
}

// SortedUniqueIds — 升序去重（mod 12 归一）
func SortedUniqueIds(ids []int) []int {
	seen := map[int]bool{}
	out := []int{}
	for _, id := range ids {
		shift := ((id % 12) + 12) % 12
		if !seen[shift] {
			seen[shift] = true
			out = append(out, shift)
		}
	}
	sort.Ints(out)
	return out
}
