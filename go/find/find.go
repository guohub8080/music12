// Package find — v6.0 反向查找、包含关系对偶反查、输出格式化、简化档、级数记谱与 Chroma 打分引擎。
//
// 行为基准：typescript/Find/** + spec/06-find.md。
package find

import (
	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/data"
)

// Re-export unified chord hash / find types as exact type aliases so *chord.Chord.Find(),
// *scale.Scale.GetScaleDegreeChord3/7(), and find.FindChord() share identical types without cycles.
type (
	FindConfig      = chord.FindConfig
	HashResult      = chord.HashResult
	ChordFindResult = chord.ChordFindResult
	FindResult      = chord.FindResult
	PcsetResult     = chord.PcsetResult
	NearestInfo     = chord.NearestInfo
	SetEntity       = chord.SetEntity
)

// BoolPtr — 便捷构造 *bool（用于可选默认 true 的配置项或 IsChordFormula: BoolPtr(false)）。
func BoolPtr(v bool) *bool { return &v }

// IntPtr — 便捷构造 *int（用于可选 RootPianoKeyId / BassPianoKeyId / Limit / TopK）。
func IntPtr(v int) *int { return &v }

// Float64Ptr — 便捷构造 *float64（用于可选 Chroma 打分参数与 WeightedMidiNote.Weight）。
func Float64Ptr(v float64) *float64 { return &v }

// IsExactEntry — cost == 0 且无 transform。
func IsExactEntry(e data.HashEntry) bool { return chord.IsExactEntry(e) }

// ChordNameOf — set 条目 = 符号·中文名；chord 条目 = 符号+formulaId。
func ChordNameOf(e data.HashEntry) string { return chord.ChordNameOf(e) }

// FindByHash — 纯音高类集层直查（3~7 音之外返回空切片，不含八度/低音/转位）。
func FindByHash(pianoKeyIds []int) []HashResult { return chord.FindByHash(pianoKeyIds) }

// FindChord — MIDI 列表 → 客观低音/原位/转位真值读法（spec/06 §1）。
func FindChord(midiList []int, cfg *FindConfig) ([]FindResult, error) {
	return chord.FindChord(midiList, cfg)
}
