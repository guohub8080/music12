// Package find — findChord / findByHash 直查（与 typescript/Find/findChord 对齐）。
package find

import (
	"errors"
	"sort"

	"github.com/guohub8080/music12/go/v5/data"
	"github.com/guohub8080/music12/go/v5/keymask"
)

// FindConfig — findChord 选项；零值 = 不过滤
type FindConfig struct {
	IsStrict         bool   // 只留完全匹配（cost 0 且无变换）
	RootNoteLocation *int   // 指定根音（pianoKeyId）；nil = 不限
	Fallback         string // "" | "pcset"
}

// FindResult — 单条读法；Type 为 "chord"（Entry 有效）或 "pcset"（Pcset 有效）
type FindResult struct {
	Type           string
	Entry          data.HashEntry
	ChordName      string
	IsExact        bool
	IsRootPosition bool
	Pcset          *PcsetResult
}

var (
	chordHashByK [8]map[uint16][]data.HashEntry
	scaleHashMap map[uint16][]data.ScaleHashEntry
)

func init() {
	for keySize := 0; keySize < 8; keySize++ {
		chordHashByK[keySize] = map[uint16][]data.HashEntry{}
	}
	for _, bucket := range data.ChordHash3 {
		chordHashByK[3][bucket.Mask] = bucket.Entries
	}
	for _, bucket := range data.ChordHash4 {
		chordHashByK[4][bucket.Mask] = bucket.Entries
	}
	for _, bucket := range data.ChordHash5 {
		chordHashByK[5][bucket.Mask] = bucket.Entries
	}
	for _, bucket := range data.ChordHash6 {
		chordHashByK[6][bucket.Mask] = bucket.Entries
	}
	for _, bucket := range data.ChordHash7 {
		chordHashByK[7][bucket.Mask] = bucket.Entries
	}
	scaleHashMap = map[uint16][]data.ScaleHashEntry{}
	for _, bucket := range data.ScaleHash {
		scaleHashMap[bucket.Mask] = bucket.Entries
	}
}

// IsExactEntry — cost===0 且无 transform
func IsExactEntry(e data.HashEntry) bool { return e.Cost == 0 && len(e.Transform) == 0 }

// ChordNameOf — set 条目 = 符号·中文名；chord 条目 = 符号+formulaId
func ChordNameOf(e data.HashEntry) string {
	if !e.IsChordFormula {
		return e.PianoKeySymbolRoot + "·" + e.CnName
	}
	return e.PianoKeySymbolRoot + e.FormulaId
}

// midiListToPianoKeys — 输入校验 + %12；唯一性按原始 midi 数判断（与 TS 一致）
func midiListToPianoKeys(midiList []int) ([]int, error) {
	if len(midiList) < 3 {
		return nil, errors.New("Input must contain at least 3 notes.")
	}
	sortedMidiList := append([]int{}, midiList...)
	sort.Ints(sortedMidiList)
	uniq := []int{}
	for i, midiValue := range sortedMidiList {
		if i > 0 && sortedMidiList[i-1] == midiValue {
			continue
		}
		uniq = append(uniq, midiValue)
	}
	if len(uniq) < 3 {
		return nil, errors.New("Input must contain at least 3 unique notes.")
	}
	ids := make([]int, len(uniq))
	for i, midiValue := range uniq {
		ids[i] = ((midiValue % 12) + 12) % 12
	}
	return ids, nil
}

// FindByHash — pianoKeyIds（可重复/乱序）→ 烘焙表条目；3~7 音之外为空
func FindByHash(pianoKeyIds []int) []data.HashEntry {
	uniq := keymask.SortedUniqueIds(pianoKeyIds)
	keySize := len(uniq)
	if keySize < 3 || keySize > 7 {
		return nil
	}
	return chordHashByK[keySize][keymask.KeyMaskFromIds(uniq)]
}

// FindChord — MIDI 列表 → 全部读法
func FindChord(midiList []int, cfg *FindConfig) ([]FindResult, error) {
	if cfg == nil {
		cfg = &FindConfig{}
	}
	ids, err := midiListToPianoKeys(midiList)
	if err != nil {
		return nil, err
	}
	var out []FindResult
	for _, entry := range FindByHash(ids) {
		if cfg.RootNoteLocation != nil && entry.PianoKeyIdRoot != *cfg.RootNoteLocation {
			continue
		}
		if cfg.IsStrict && !IsExactEntry(entry) {
			continue
		}
		out = append(out, FindResult{
			Type:           "chord",
			Entry:          entry,
			ChordName:      ChordNameOf(entry),
			IsExact:        IsExactEntry(entry),
			IsRootPosition: cfg.RootNoteLocation != nil,
		})
	}
	if len(out) == 0 && cfg.Fallback == "pcset" && !cfg.IsStrict {
		out = append(out, FindResult{Type: "pcset", Pcset: FindPcset(ids)})
	}
	return out, nil
}
