// 调式查询三件 + 公式查询三件——与 typescript/ScaleMode、ChordFormula methods 对齐。
package scalemode

import (
	"fmt"

	"github.com/guohub8080/music12/go/v5/data"
)

// ByTags — 标签交集查询（镜像 getScaleModeByTags）。
func ByTags(tags []string) []*data.ScaleModeData {
	out := []*data.ScaleModeData{}
	for modeIndex := range data.ScaleModes {
		modeData := &data.ScaleModes[modeIndex]
		if hasAllTags(modeData.Tags, tags) {
			out = append(out, modeData)
		}
	}
	return out
}

// MetaById — 按调式 ID 取元数据；未知 ID 报错（错误串与 TS 逐字一致）。
func MetaById(scaleModeId string) (*data.ScaleModeData, error) {
	for modeIndex := range data.ScaleModes {
		if data.ScaleModes[modeIndex].Id == scaleModeId {
			return &data.ScaleModes[modeIndex], nil
		}
	}
	return nil, fmt.Errorf("Scale mode not found: %s", scaleModeId)
}

// AllMetaList — 全部调式元数据（定义序，63 条）。
func AllMetaList() []*data.ScaleModeData {
	out := make([]*data.ScaleModeData, len(data.ScaleModes))
	for modeIndex := range data.ScaleModes {
		out[modeIndex] = &data.ScaleModes[modeIndex]
	}
	return out
}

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
