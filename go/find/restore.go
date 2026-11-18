// restore — 读法条目 → 实体还原。
// RestoreSet：special-set 实体；RestoreChord：完整 Chord 实例（变换链回放）。
package find

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/guohub8080/music12/go/v5/chord"
	"github.com/guohub8080/music12/go/v5/data"
)

// SetEntity — special-set 实体（与 TS restoreSet 返回形状对齐）
type SetEntity struct {
	SetId        string
	CnName       string
	Name         string
	Forte        string
	ScoreDisplay data.ScoreDisplay
	Offsets      []int
	Tags         []string
	Root         int
	Symbol       string
	PianoKeyIds  []int
}

// RestoreSet — set 条目 → SetEntity；chord 条目返回 nil
func RestoreSet(entry data.HashEntry) *SetEntity {
	if entry.IsChordFormula {
		return nil
	}
	for _, setEntry := range data.SpecialSets {
		if setEntry.Id != entry.FormulaId {
			continue
		}
		pianoKeyIds := []int{entry.PianoKeyIdRoot}
		for _, offset := range setEntry.Offsets {
			pianoKeyIds = append(pianoKeyIds, (entry.PianoKeyIdRoot+offset)%12)
		}
		sort.Ints(pianoKeyIds)
		return &SetEntity{
			SetId:        setEntry.Id,
			CnName:       setEntry.CnName,
			Name:         setEntry.Name,
			Forte:        setEntry.Forte,
			ScoreDisplay: setEntry.ScoreDisplay,
			Offsets:      setEntry.Offsets,
			Tags:         setEntry.Tags,
			Root:         entry.PianoKeyIdRoot,
			Symbol:       entry.PianoKeySymbolRoot,
			PianoKeyIds:  pianoKeyIds,
		}
	}
	return nil
}

// RestoreChord — chord 条目 → Chord 实例（按 omit → sharp → flat → add 顺序回放变换）
func RestoreChord(entry data.HashEntry) (*chord.Chord, error) {
	if !entry.IsChordFormula {
		return nil, nil
	}
	restoredChord, err := chord.NewChord(entry.PianoKeyIdRoot, entry.FormulaId)
	if err != nil {
		return nil, err
	}
	for _, pair := range entry.Transform {
		for _, degree := range pair.Value {
			switch pair.Key {
			case "omit":
				restoredChord.SetOmit(degree)
			case "sharp":
				if _, err := restoredChord.Set("#" + strconv.Itoa(degree)); err != nil {
					return nil, err
				}
			case "flat":
				if _, err := restoredChord.Set("b" + strconv.Itoa(degree)); err != nil {
					return nil, err
				}
			case "add":
				if _, err := restoredChord.Set(strconv.Itoa(degree)); err != nil {
					return nil, err
				}
			default:
				return nil, fmt.Errorf("unknown transform key: %s", pair.Key)
			}
		}
	}
	return restoredChord, nil
}

// RestoreChordIds — chord 条目 → 键集（根音 + 公式半音 %12，去重排序）；set 条目返回 nil
func RestoreChordIds(entry data.HashEntry) []int {
	if !entry.IsChordFormula {
		return nil
	}
	for _, formula := range data.ChordFormulas {
		if formula.Id != entry.FormulaId {
			continue
		}
		keySet := map[int]bool{entry.PianoKeyIdRoot: true}
		for _, semitone := range formula.SemitonesList {
			keySet[(entry.PianoKeyIdRoot+semitone)%12] = true
		}
		out := make([]int, 0, len(keySet))
		for key := range keySet {
			out = append(out, key)
		}
		sort.Ints(out)
		return out
	}
	return nil
}

// RenderTransform — 变换原子 → 显示串（omit5 ♯9 ♭13 add2，空格连接；括号由调用方加）
func RenderTransform(transform []data.TransformKV) string {
	parts := []string{}
	for _, pair := range transform {
		for _, degree := range pair.Value {
			switch pair.Key {
			case "omit":
				parts = append(parts, "omit"+strconv.Itoa(degree))
			case "flat":
				parts = append(parts, "♭"+strconv.Itoa(degree))
			case "sharp":
				parts = append(parts, "♯"+strconv.Itoa(degree))
			case "add":
				parts = append(parts, "add"+strconv.Itoa(degree))
			}
		}
	}
	return strings.Join(parts, " ")
}
