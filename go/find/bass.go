// bass 便利层三件套（纯函数，与 typescript/Find/findChord/methods/bassUtils.ts 对齐）。
package find

import (
	"errors"

	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/pianokey"
)

// GetBassPianoKeyId — 最低音非负正模 pianoKeyId（单音合法；空数组报错）。
func GetBassPianoKeyId(midiList []int) (int, error) {
	if len(midiList) == 0 {
		return 0, errors.New("Input must be a non-empty array.")
	}
	minVal := midiList[0]
	for _, value := range midiList[1:] {
		if value < minVal {
			minVal = value
		}
	}
	return ((minVal % 12) + 12) % 12, nil
}

// IsInversion — 低音 ≠ 读法根音（与 IsRootPosition 互补）。
func IsInversion(entry data.HashEntry, midiList []int) (bool, error) {
	bass, err := GetBassPianoKeyId(midiList)
	if err != nil {
		return false, err
	}
	return bass != entry.RootPianoKeyId, nil
}

func defaultBase(entry data.HashEntry) string {
	if entry.IsChordFormula && !entry.ScoreDisplay.IsObject {
		return entry.RootPianoKeySymbol + entry.ScoreDisplay.Text
	}
	return ChordNameOf(entry)
}

// SlashDisplay — 转位斜线记谱（如 "C/E"）；base 为空串时用默认基底。
func SlashDisplay(entry data.HashEntry, midiList []int, base string) (string, error) {
	baseStr := base
	if baseStr == "" {
		baseStr = defaultBase(entry)
	}
	bass, err := GetBassPianoKeyId(midiList)
	if err != nil {
		return "", err
	}
	if bass == entry.RootPianoKeyId {
		return baseStr, nil
	}
	return baseStr + "/" + pianokey.Symbols[bass], nil
}
