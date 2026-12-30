// Package factory — 工厂四件套，音名快捷入口（v6.0）。
//
// 行为基准：typescript/factory/{getNote,getChord,getScale,getInterval}.ts。
// getNote 的默认八度是 5（TS 签名 octave = 5）；类构造默认是 4，两者刻意不同。
package factory

import (
	"errors"
	"strings"

	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/interval"
	"github.com/guohub8080/music12/go/v6/note"
	"github.com/guohub8080/music12/go/v6/scale"
)

var stepList = map[string]bool{
	"C": true, "D": true, "E": true, "F": true, "G": true, "A": true, "B": true,
}

// GetNote — 音名+变音+八度（默认 5）→ Note。step 自动 trim+大写。
func GetNote(step string, alter int, octave int) (*note.Note, error) {
	normalizedStep := strings.ToUpper(strings.TrimSpace(step))
	if !stepList[normalizedStep] {
		return nil, errors.New("Invalid step.")
	}
	if alter > 2 || alter < -2 {
		return nil, errors.New("Invalid alter.")
	}
	return note.NewNote(normalizedStep, alter, octave)
}

// GetNoteDefaultOctave — TS getNote(step, alter) 的默认八度 5 变体。
func GetNoteDefaultOctave(step string, alter int) (*note.Note, error) {
	return GetNote(step, alter, 5)
}

// GetChord — 音名+变音+18 原子骨架 ID → Chord（对新建入口隐藏 97 预置词表，spec/04 §7）。
func GetChord(step string, alter int, skeleton chord.SkeletonId) (*chord.Chord, error) {
	rootNote, err := GetNoteDefaultOctave(step, alter)
	if err != nil {
		return nil, err
	}
	return chord.New(rootNote.PianoKeyId(), skeleton)
}

// GetScale — 音名+变音+调式/档案/别名 ID → Scale（mode 自动 trim+大写，spec/05 §9）。
func GetScale(step string, alter int, modeOrProfileId string) (*scale.Scale, error) {
	rootNote, err := GetNoteDefaultOctave(step, alter)
	if err != nil {
		return nil, err
	}
	return scale.New(rootNote.PianoKeyId(), strings.ToUpper(strings.TrimSpace(modeOrProfileId)))
}

// GetInterval — 音程类型+度数 → Interval（type 自动 trim）。
func GetInterval(intervalType string, num int) (*interval.Interval, error) {
	return interval.NewInterval(strings.TrimSpace(intervalType), num)
}
