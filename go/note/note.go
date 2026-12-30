// Package note — 音符（step + alter + octave → pianoKeyId / pitchValue）。
//
// 数据驱动：35 拼法表（static-data/notes）是唯一事实源，构造时按 (step, alter)
// 命中一行 *data.NoteData，派生字段全部来自表，零重复逻辑。
package note

import (
	"errors"
	"fmt"
	"strconv"

	data "github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/pianokey"
)

// ErrInvalidNote — step ∉ {C,D,E,F,G,A,B} 或 alter ∉ [-2,2]（表外拼法）。
var ErrInvalidNote = errors.New("note: invalid step/alter (step ∈ C D E F G A B, alter ∈ [-2,2])")

// Note — 具有绝对音高的音符。Octave 为逻辑八度；Meta 为拼法表命中行。
type Note struct {
	Octave int
	Meta   *data.NoteData
}

// NewNote — 构造音符（TS: new Note(step, alter, octave)）。
func NewNote(step string, alter int, octave int) (*Note, error) {
	for noteIndex := range data.Notes {
		noteData := &data.Notes[noteIndex]
		if noteData.Step == step && noteData.Alter == alter {
			return &Note{Octave: octave, Meta: noteData}, nil
		}
	}
	return nil, fmt.Errorf("%w: step=%q alter=%d", ErrInvalidNote, step, alter)
}

func (note *Note) Step() string     { return note.Meta.Step }
func (note *Note) Alter() int       { return note.Meta.Alter }
func (note *Note) ArtName() string  { return note.Meta.ArtName }
func (note *Note) MathName() string { return note.Meta.MathName }
func (note *Note) FifthValue() int  { return note.Meta.FifthValue }
func (note *Note) IsNormal() bool   { return note.Meta.IsNormal }
func (note *Note) IsBlack() bool    { return note.Meta.IsBlack }
func (note *Note) PianoKeyId() int  { return note.Meta.PianoKeyId }
func (note *Note) Semitone() int    { return note.Meta.Semitone }
func (note *Note) StepId() int      { return note.Meta.StepId }

// PianoKeySymbol — 该音落在哪个钢琴键（单字母符号）。
func (note *Note) PianoKeySymbol() string { return note.Meta.PianoKeySymbol }

// PitchValue — 绝对音高 = 逻辑八度 × 12 + 原始半音（C4=48）。
// 正向非单射：C♭4 → 47 ≡ B3；B♯3 → 48 ≡ C4。反向用 pianokey.FromPitchInt。
func (note *Note) PitchValue() int { return note.Octave*12 + note.Meta.Semitone }

// SimpleDescription — 如 "C♯4"。
func (note *Note) SimpleDescription() string { return note.ArtName() + strconv.Itoa(note.Octave) }

// SemitoneMove — 半音移动（镜像 TS cls_semitoneMove：优先自然音；黑键上行选升号、下行选降号）。
func (note *Note) SemitoneMove(moveStep int) (*Note, error) {
	if moveStep == 0 {
		return NewNote(note.Step(), note.Alter(), note.Octave)
	}
	targetOctave, targetKeyId := pianokey.FromPitchInt(note.PitchValue() + moveStep)
	var candidates []*Note
	for i := range data.Notes {
		nd := &data.Notes[i]
		if nd.PianoKeyId == targetKeyId && nd.IsNormal && nd.Alter >= -1 && nd.Alter <= 1 {
			n, err := NewNote(nd.Step, nd.Alter, targetOctave)
			if err != nil {
				return nil, err
			}
			candidates = append(candidates, n)
		}
	}
	for _, c := range candidates {
		if c.Alter() == 0 {
			return c, nil
		}
	}
	if moveStep > 0 {
		for _, c := range candidates {
			if c.Alter() > 0 {
				return c, nil
			}
		}
		return nil, errors.New("No sharp note found at this location.")
	}
	for _, c := range candidates {
		if c.Alter() < 0 {
			return c, nil
		}
	}
	return nil, errors.New("No flat note found at this location.")
}
