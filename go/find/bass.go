// bass 便利层三件套（P4 裁决：纯函数，不入身份层），与 typescript Find/findChord/methods/bassUtils 对齐。
package find

import (
	"errors"

	"github.com/guohub8080/music12/go/v5/data"
	"github.com/guohub8080/music12/go/v5/pianokey"
)

// GetBassPianoKeyId — 最低音 %12（单音合法；空/非数组在类型层即拒绝）
func GetBassPianoKeyId(midiList []int) (int, error) {
	if len(midiList) == 0 {
		return 0, errors.New("Input must be a non-empty array.")
	}
	min := midiList[0]
	for _, value := range midiList {
		if value < min {
			min = value
		}
	}
	return ((min % 12) + 12) % 12, nil
}

// IsInversion — 低音 ≠ 读法根音（与 isRootPosition 正交）
func IsInversion(entry data.HashEntry, midiList []int) (bool, error) {
	bass, err := GetBassPianoKeyId(midiList)
	if err != nil {
		return false, err
	}
	return bass != entry.PianoKeyIdRoot, nil
}

// defaultBase — chord 条目且 scoreDisplay 为字符串时 = 符号+显示；否则 chordName
func defaultBase(entry data.HashEntry) string {
	if entry.IsChordFormula && !entry.ScoreDisplay.IsObject {
		return entry.PianoKeySymbolRoot + entry.ScoreDisplay.Text
	}
	return ChordNameOf(entry)
}

// SlashDisplay — 转位斜线记谱（如 "C/E"）；base 为空串时用默认基底
func SlashDisplay(entry data.HashEntry, midiList []int, base string) (string, error) {
	baseStr := base
	if baseStr == "" {
		baseStr = defaultBase(entry)
	}
	bass, err := GetBassPianoKeyId(midiList)
	if err != nil {
		return "", err
	}
	if bass == entry.PianoKeyIdRoot {
		return baseStr, nil
	}
	return baseStr + "/" + pianokey.Symbols[bass], nil
}
