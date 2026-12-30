// Note 方法族——getNoteByPianoKeyId / getUpwardPianoKeyGap / normalizeOctave / 三个随机音符。
// 与 typescript/Note/methods/ 对齐；随机源显式注入（Rng 接口）保持纯计算可测。
package note

import (
	"fmt"
	"math/rand"

	"github.com/guohub8080/music12/go/v6/data"
)

// Rng — 随机源抽象（*rand.Rand 天然满足）。移植契约：不引入第三方依赖，
// 随机性由调用方注入，库本体保持确定性。
type Rng interface {
	Intn(n int) int
}

// GetNoteByPianoKeyId — 按钢琴键取拼法数组。
// 默认最简表示（白键 1 个、黑键 2 个）；isComplexIncluded 取全部等音。
func GetNoteByPianoKeyId(pianoKeyId int, config *ByPianoKeyIdConfig) ([]*Note, error) {
	if pianoKeyId < 0 || pianoKeyId > 11 {
		return nil, fmt.Errorf("pianoKeyId must be between 0 and 11.")
	}
	octave := 4
	complexIncluded := false
	if config != nil {
		if config.Octave != nil {
			octave = *config.Octave
		}
		complexIncluded = config.IsComplexIncluded
	}
	out := []*Note{}
	for noteIndex := range data.Notes {
		noteData := &data.Notes[noteIndex]
		if noteData.PianoKeyId != pianoKeyId {
			continue
		}
		if !complexIncluded && !noteData.IsNormal {
			continue
		}
		n, err := NewNote(noteData.Step, noteData.Alter, octave)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

// ByPianoKeyIdConfig — octave 默认 4；IsComplexIncluded 默认 false。
type ByPianoKeyIdConfig struct {
	Octave            *int
	IsComplexIncluded bool
}

// GetUpwardPianoKeyGap — 从 base 到 target 的向上半音距离（0-11）。
// TS 用 Base12Radix：同八度差为负时跨八度重算（等价于 +12）。
func GetUpwardPianoKeyGap(basePianoKeyId int, targetPianoKeyId int) int {
	gap := targetPianoKeyId - basePianoKeyId
	if gap < 0 {
		return 12 + gap
	}
	return gap
}

// OctaveChoice — normalizeOctave 的输入：单值或数组（数组随机取一）。
type OctaveChoice struct {
	Value int
	List  []int
}

// NormalizeOctave — 八度参数规范化（数组走随机取一）。
func NormalizeOctave(rng Rng, octave OctaveChoice) (int, error) {
	if octave.List != nil {
		if len(octave.List) == 0 {
			return 0, fmt.Errorf("Octave array must not be empty.")
		}
		return octave.List[rng.Intn(len(octave.List))], nil
	}
	return octave.Value, nil
}

// RandomNoteConfig — 随机音符选项（Octave 默认 4；IsNormal 默认 true）。
type RandomNoteConfig struct {
	Octave   *OctaveChoice
	IsNormal *bool
}

func randomFrom(rng Rng, filter func(*data.NoteData) bool) (*data.NoteData, error) {
	pool := []*data.NoteData{}
	for noteIndex := range data.Notes {
		if filter(&data.Notes[noteIndex]) {
			pool = append(pool, &data.Notes[noteIndex])
		}
	}
	if len(pool) == 0 {
		return nil, fmt.Errorf("Random note source exhausted (data corruption?)")
	}
	return pool[rng.Intn(len(pool))], nil
}

func octOrDefault(cfg *RandomNoteConfig) OctaveChoice {
	if cfg != nil && cfg.Octave != nil {
		return *cfg.Octave
	}
	return OctaveChoice{Value: 4}
}

func isNormalOrDefault(cfg *RandomNoteConfig) bool {
	if cfg != nil && cfg.IsNormal != nil {
		return *cfg.IsNormal
	}
	return true
}

// GetWhiteRandomNote — 白键随机音符（isNormal=true 即 7 个自然音 alter===0）。
func GetWhiteRandomNote(rng Rng, cfg *RandomNoteConfig) (*Note, error) {
	isNormal := isNormalOrDefault(cfg)
	var obj *data.NoteData
	var err error
	if isNormal {
		obj, err = randomFrom(rng, func(x *data.NoteData) bool { return x.Alter == 0 })
	} else {
		obj, err = randomFrom(rng, func(x *data.NoteData) bool { return !x.IsBlack })
	}
	if err != nil {
		return nil, err
	}
	oct, err := NormalizeOctave(rng, octOrDefault(cfg))
	if err != nil {
		return nil, err
	}
	return NewNote(obj.Step, obj.Alter, oct)
}

// GetBlackRandomNote — 黑键随机音符（isNormal=true 即 5 个常用黑键）。
func GetBlackRandomNote(rng Rng, cfg *RandomNoteConfig) (*Note, error) {
	isNormal := isNormalOrDefault(cfg)
	var obj *data.NoteData
	var err error
	if isNormal {
		obj, err = randomFrom(rng, func(x *data.NoteData) bool { return x.IsBlack && x.IsNormal })
	} else {
		obj, err = randomFrom(rng, func(x *data.NoteData) bool { return x.IsBlack })
	}
	if err != nil {
		return nil, err
	}
	oct, err := NormalizeOctave(rng, octOrDefault(cfg))
	if err != nil {
		return nil, err
	}
	return NewNote(obj.Step, obj.Alter, oct)
}

// GetCasualRandomNote — 全部 35 拼法随机取一。
func GetCasualRandomNote(rng Rng, cfg *RandomNoteConfig) (*Note, error) {
	obj, err := randomFrom(rng, func(x *data.NoteData) bool { return true })
	if err != nil {
		return nil, err
	}
	oct, err := NormalizeOctave(rng, octOrDefault(cfg))
	if err != nil {
		return nil, err
	}
	return NewNote(obj.Step, obj.Alter, oct)
}

// NewDefaultRng — 便捷随机源（math/rand，非确定性，等价 TS Math.random 用法）。
func NewDefaultRng() Rng {
	return rand.New(rand.NewSource(rand.Int63()))
}
