// 和弦公式查询三件——与 typescript/ChordFormula/methods/ 对齐。
package chordformula

import (
	"fmt"

	"github.com/guohub8080/music12/go/v5/data"
)

// ByTags — 标签交集查询（调式必须同时含所有标签；空标签返回全部）。
// 镜像 getChordFormulaByTags 的交集语义。
func ByTags(tags []string) []*data.ChordFormulaData {
	out := []*data.ChordFormulaData{}
	for formulaIndex := range data.ChordFormulas {
		formulaData := &data.ChordFormulas[formulaIndex]
		if hasAllTags(formulaData.Tags, tags) {
			out = append(out, formulaData)
		}
	}
	return out
}

// MetaById — 按公式 ID 取元数据；未知 ID 报错（错误串与 TS 逐字一致）。
func MetaById(chordFormulaId string) (*data.ChordFormulaData, error) {
	for formulaIndex := range data.ChordFormulas {
		if data.ChordFormulas[formulaIndex].Id == chordFormulaId {
			return &data.ChordFormulas[formulaIndex], nil
		}
	}
	return nil, fmt.Errorf("Chord formula not found: %s", chordFormulaId)
}

// AllMetaList — 全部公式元数据（定义序，97 条）。
func AllMetaList() []*data.ChordFormulaData {
	out := make([]*data.ChordFormulaData, len(data.ChordFormulas))
	for formulaIndex := range data.ChordFormulas {
		out[formulaIndex] = &data.ChordFormulas[formulaIndex]
	}
	return out
}

// HasAllTags — want 的每个标签都在 have 里。
func hasAllTags(have []string, want []string) bool {
	for _, wantedTag := range want {
		found := false
		for _, haveTag := range have {
			if haveTag == wantedTag {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
