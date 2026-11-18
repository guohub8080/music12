// 调式族分组 + deriveTags + getChordTransformByPianoKeyIds + GetNormalRandomNote
// —— 补齐 TS 根导出面（index.ts）中尚未移植的四件。
package scalemode

import "github.com/guohub8080/music12/go/v5/data"

// Groups — 按调式族分组的调式 ID（镜像 SCALE_MODE_GROUPS，含漂移防线组）。
// 组键与 TS 完全一致；新增调式必须入组（防漂移断言在 TS 测试侧）。
var Groups = map[string][]string{
	// 自然大调族（含 IONIAN/AEOLIAN 别名键）
	"DIATONIC": {
		"NATURAL_MAJOR", "IONIAN", "DORIAN", "PHRYGIAN", "LYDIAN",
		"MIXOLYDIAN", "NATURAL_MINOR", "AEOLIAN", "LOCRIAN",
	},
	// 和声大调（七调式制）
	"HARMONIC_MAJOR": {
		"HARMONIC_MAJOR", "DORIAN_FLAT5", "PHRYGIAN_FLAT4", "LYDIAN_FLAT3",
		"MIXOLYDIAN_FLAT2", "LYDIAN_AUGMENTED_SHARP2", "LOCRIAN_DOUBLE_FLAT7",
	},
	"MELODIC_MAJOR": {"MELODIC_MAJOR_DESCENDING"},
	// 和声小调族
	"HARMONIC_MINOR": {
		"HARMONIC_MINOR", "LOCRIAN_SHARP6", "IONIAN_SHARP5", "DORIAN_SHARP4",
		"PHRYGIAN_DOMINANT", "LYDIAN_SHARP2", "ULTRA_LOCRIAN",
	},
	// 旋律小调族
	"MELODIC_MINOR": {
		"MELODIC_MINOR_ASCENDING", "DORIAN_FLAT2", "LYDIAN_AUGMENTED",
		"LYDIAN_DOMINANT", "LOCRIAN_SHARP2", "MIXOLYDIAN_FLAT6", "ALTERED",
	},
	// 双重和声调式族
	"DOUBLE_HARMONIC": {
		"DOUBLE_HARMONIC_MAJOR", "HUNGARIAN_MINOR", "ORIENTAL",
		"IONIAN_SHARP2_SHARP5", "LYDIAN_SHARP2_SHARP6", "ULTRAPHRYGIAN",
	},
	// 中国五声
	"CHINESE_PENTATONIC": {"GONG", "SHANG", "JUE", "ZHI", "YU"},
	// 雅乐七声
	"CHINESE_YAYUE": {"YA_YUE_GONG", "YA_YUE_SHANG", "YA_YUE_JUE", "YA_YUE_ZHI", "YA_YUE_YU"},
	// 清乐七声
	"CHINESE_QINGYUE": {"QING_YUE_GONG", "QING_YUE_SHANG", "QING_YUE_JUE", "QING_YUE_ZHI", "QING_YUE_YU"},
	// 燕乐七声
	"CHINESE_YANYUE": {"YAN_YUE_GONG", "YAN_YUE_SHANG", "YAN_YUE_JUE", "YAN_YUE_ZHI", "YAN_YUE_YU"},
	"NEAPOLITAN":     {"NEAPOLITAN_MAJOR", "NEAPOLITAN_MINOR"},
	"HUNGARIAN":      {"HUNGARIAN_MAJOR"},
	// 对称/特构六声（P3 批次）
	"SYMMETRIC_HEXATONIC": {"WHOLE_TONE", "PROMETHEUS", "AUGMENTED"},
}

// Ids — 全部调式 ID（定义序，63 条）。
func Ids() []string {
	out := make([]string, 0, len(data.ScaleModes))
	for index := range data.ScaleModes {
		out = append(out, data.ScaleModes[index].Id)
	}
	return out
}

// GroupOf — 调式 ID 所属的全部组键（无组返回空）。
func GroupOf(scaleModeId string) []string {
	out := []string{}
	// map 迭代无序；按键名排序保证稳定
	keys := make([]string, 0, len(Groups))
	for key := range Groups {
		keys = append(keys, key)
	}
	sortStrings(keys)
	for _, key := range keys {
		for _, id := range Groups[key] {
			if id == scaleModeId {
				out = append(out, key)
				break
			}
		}
	}
	return out
}

func sortStrings(values []string) {
	for index := 1; index < len(values); index++ {
		for insertPos := index; insertPos > 0 && values[insertPos] < values[insertPos-1]; insertPos-- {
			values[insertPos], values[insertPos-1] = values[insertPos-1], values[insertPos]
		}
	}
}
