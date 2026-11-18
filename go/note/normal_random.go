package note

import "github.com/guohub8080/music12/go/v5/data"

// GetNormalRandomNote — 常用随机音符（黑白键都含，变化音不超过 1，isNormal 共 17 条）。
// 镜像 TS getNormalRandomNote(options?: {octave})：octave 为 nil 时默认 4。
func GetNormalRandomNote(rng Rng, cfg *RandomNoteConfig) (*Note, error) {
	obj, err := randomFrom(rng, func(x *data.NoteData) bool { return x.IsNormal })
	if err != nil {
		return nil, err
	}
	oct, err := NormalizeOctave(rng, octOrDefault(cfg))
	if err != nil {
		return nil, err
	}
	return NewNote(obj.Step, obj.Alter, oct)
}
