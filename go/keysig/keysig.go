// Package keysig — 调号域（key-signature）移植。
//
// 行为基准：typescript/KeySignature/methods/{getStaveAlterByNote,
// getAlterStepListByNum,getScaleByStaveAlters,circleNavigation}.ts。
// 概念裁决（用户2）：临时记号不存在——音符永远是 (step, alter)，
// 本包只管调号本身（关系调/等音调/相邻调/调号距离）。
package keysig

import (
	"fmt"

	"github.com/guohub8080/music12/go/v5/data"
	"github.com/guohub8080/music12/go/v5/fifth"
)

// 本位字母的五度圈位
var fifthPos = map[string]int{"C": 0, "G": 1, "D": 2, "A": 3, "E": 4, "B": 5, "F": -1}

// 按圈位排列的字母序列（圈位 mod 7 → 字母）
var fifthLetters = [7]string{"C", "G", "D", "A", "E", "B", "F"}

// 本位字母半音位（等音查找用）
var letterSemi = map[string]int{"C": 0, "D": 2, "E": 4, "F": 5, "G": 7, "A": 9, "B": 11}

// 等音枚举序（复刻 Object.keys 插入序）
var letterOrder = [7]string{"C", "D", "E", "F", "G", "A", "B"}

// KeyTonic 调主音：拼写 + 同名大调调号数（♯正♭负）。
type KeyTonic struct {
	Step        string
	Alter       int
	StaveAlters int
}

// KeyPoint 调号距离计算端点。
type KeyPoint struct {
	Step  string
	Alter int
}

func posOf(step string, alter int) int {
	return fifthPos[step] + 7*alter
}

// 圈位 → 主音拼写（字母按 mod 7 定，变音 = (圈位 − 字母位)/7，恒为整数）
func tonicOf(pos int) KeyTonic {
	letter := fifthLetters[((pos%7)+7)%7]
	alter := (pos - fifthPos[letter]) / 7
	return KeyTonic{Step: letter, Alter: alter, StaveAlters: pos}
}

func assertTonic(step string, alter int) error {
	if _, ok := fifthPos[step]; !ok {
		return fmt.Errorf("Invalid step: %s", step)
	}
	if alter > 2 || alter < -2 {
		return fmt.Errorf("Invalid alter: %d", alter)
	}
	return nil
}

// GetStaveAlterByNote 音符 → 以其为根音的全部调性（大调+小调）。
func GetStaveAlterByNote(step string, alter int) ([]data.FifthData, error) {
	out := []data.FifthData{}
	for _, entry := range data.Fifth {
		if entry.CircleId >= 0 && entry.CircleId <= 12 && entry.RawNoteStep == step && entry.RawNoteAlter == alter {
			out = append(out, entry)
		}
	}
	if len(out) == 0 {
		suffix := ""
		if alter > 0 {
			suffix = "#"
		} else if alter < 0 {
			suffix = "b"
		}
		return nil, fmt.Errorf("No matching scale found for the given note: %s%s", step, suffix)
	}
	return out, nil
}

// GetAlterStepListByNum 调号数 → 升降音名列表（五度圈顺序）。
func GetAlterStepListByNum(num int) ([]string, error) {
	if num == 0 {
		return []string{}, nil
	}
	if num > 7 || num < -7 {
		return nil, fmt.Errorf("Invalid num: must be between -7 and 7.")
	}
	if num > 0 {
		return append([]string{}, fifth.SHARP_ORDER[:num]...), nil
	}
	flatCount := -num
	return append([]string{}, fifth.FLAT_ORDER[:flatCount]...), nil
}

// GetScaleByStaveAlters 调号数 → 调性记录。
// |x|≤6 只返回常用调（排除主音被替换）；±7 返回全部（含等音异名）。
func GetScaleByStaveAlters(staveAlter int) ([]data.FifthData, error) {
	abs := staveAlter
	if abs < 0 {
		abs = -abs
	}
	if abs > 7 {
		return nil, fmt.Errorf("Invalid staveAlter: must be between -7 and 7.")
	}
	out := []data.FifthData{}
	if abs <= 6 {
		for _, entry := range data.Fifth {
			if entry.CircleId >= 0 && entry.CircleId <= 12 &&
				entry.RawStaveAlters == staveAlter && !entry.IsTonicReplaced {
				out = append(out, entry)
			}
		}
		return out, nil
	}
	for _, entry := range data.Fifth {
		if entry.RawStaveAlters == staveAlter {
			out = append(out, entry)
		}
	}
	return out, nil
}

// GetRelativeMinor 关系小调（同调号）：大调主音 → 下小三度主音。圈位 +3。
// D♯ 大调 → b♯ 小调（共享 9♯，理论调位置数学天然优雅）。
func GetRelativeMinor(step string, alter int) (KeyTonic, error) {
	if err := assertTonic(step, alter); err != nil {
		return KeyTonic{}, err
	}
	pos := posOf(step, alter)
	relativeMinor := tonicOf(pos + 3)
	relativeMinor.StaveAlters = pos // 共享调号：关系调定义即同调号
	return relativeMinor, nil
}

// GetRelativeMajor 关系大调（同调号）：小调主音 → 上小三度主音。圈位 −3。
func GetRelativeMajor(step string, alter int) (KeyTonic, error) {
	if err := assertTonic(step, alter); err != nil {
		return KeyTonic{}, err
	}
	pos := posOf(step, alter)
	return tonicOf(pos - 3), nil
}

// GetEnharmonicKey 等音调对：同琴键位的另一拼写（|alter| ≤ 1 内恒存在）。
func GetEnharmonicKey(step string, alter int) (KeyTonic, error) {
	if err := assertTonic(step, alter); err != nil {
		return KeyTonic{}, err
	}
	keyId := ((letterSemi[step]+alter)%12 + 12) % 12
	for _, letter := range letterOrder {
		for _, alterCandidate := range [3]int{-1, 0, 1} {
			if letter == step && alterCandidate == alter {
				continue
			}
			if ((letterSemi[letter]+alterCandidate)%12+12)%12 == keyId {
				return tonicOf(posOf(letter, alterCandidate)), nil
			}
		}
	}
	return KeyTonic{}, fmt.Errorf("No enharmonic sibling for %s%d(理论不可达)", step, alter)
}

// Neighbors 相邻调对。
type Neighbors struct {
	Dominant    KeyTonic // 属调（+1 升号方向）
	Subdominant KeyTonic // 下属调（+1 降号方向）
}

// GetNeighborKeys 相邻调导航：五度圈「转调旅程」的核心操作。
func GetNeighborKeys(step string, alter int) (Neighbors, error) {
	if err := assertTonic(step, alter); err != nil {
		return Neighbors{}, err
	}
	pos := posOf(step, alter)
	return Neighbors{Dominant: tonicOf(pos + 1), Subdominant: tonicOf(pos - 1)}, nil
}

// GetKeySignatureDistance 调号距离（默认升号方向，绕圈 0..11）。
func GetKeySignatureDistance(from, to KeyPoint) (int, error) {
	return GetKeySignatureDistanceWithDirection(from, to, true)
}

// GetKeySignatureDistanceWithDirection isAscending=false 沿降号方向取距。
// 两方向距离之和恒为 12（或同为 0）。
func GetKeySignatureDistanceWithDirection(from, to KeyPoint, isAscending bool) (int, error) {
	if err := assertTonic(from.Step, from.Alter); err != nil {
		return 0, err
	}
	if err := assertTonic(to.Step, to.Alter); err != nil {
		return 0, err
	}
	diff := posOf(to.Step, to.Alter) - posOf(from.Step, from.Alter)
	wrapped := ((diff % 12) + 12) % 12
	if isAscending {
		return wrapped, nil
	}
	return (12 - wrapped) % 12, nil
}
