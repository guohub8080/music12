package scalemode

import "github.com/guohub8080/music12/go/v6/data"

// Groups — 按调式族分组的 45 个唯一调式结构 ID（零重复，并集恰为全部 45 个唯一结构，镜像 TS SCALE_MODE_GROUPS）。
var Groups = map[string][]string{
	// 自然七调式 (7)
	"DIATONIC": {
		"NATURAL_MAJOR", "DORIAN", "PHRYGIAN", "LYDIAN",
		"MIXOLYDIAN", "NATURAL_MINOR", "LOCRIAN",
	},
	// 和声大调族 (7)
	"HARMONIC_MAJOR": {
		"HARMONIC_MAJOR", "DORIAN_FLAT5", "PHRYGIAN_FLAT4", "LYDIAN_FLAT3",
		"MIXOLYDIAN_FLAT2", "LYDIAN_AUGMENTED_SHARP2", "LOCRIAN_DOUBLE_FLAT7",
	},
	// 旋律大调 (1；同时为旋律小调 V 级 Mixolydian ♭6 的唯一底层结构)
	"MELODIC_MAJOR": {"MELODIC_MAJOR_DESCENDING"},
	// 和声小调族 (7)
	"HARMONIC_MINOR": {
		"HARMONIC_MINOR", "LOCRIAN_SHARP6", "IONIAN_SHARP5", "DORIAN_SHARP4",
		"PHRYGIAN_DOMINANT", "LYDIAN_SHARP2", "ULTRA_LOCRIAN",
	},
	// 旋律小调族其余 6 个独有结构 (6)
	"MELODIC_MINOR": {
		"MELODIC_MINOR_ASCENDING", "DORIAN_FLAT2", "LYDIAN_AUGMENTED",
		"LYDIAN_DOMINANT", "LOCRIAN_SHARP2", "ALTERED",
	},
	// 双重和声调式族 (6)
	"DOUBLE_HARMONIC": {
		"DOUBLE_HARMONIC_MAJOR", "HUNGARIAN_MINOR", "ORIENTAL",
		"IONIAN_SHARP2_SHARP5", "LYDIAN_SHARP2_SHARP6", "ULTRAPHRYGIAN",
	},
	// 中国传统五声 (5)
	"CHINESE_PENTATONIC": {"GONG", "SHANG", "JUE", "ZHI", "YU"},
	// 其他常用系 (3)
	"NEAPOLITAN": {"NEAPOLITAN_MAJOR", "NEAPOLITAN_MINOR"},
	"HUNGARIAN":  {"HUNGARIAN_MAJOR"},
	// 对称/特构六声 (3)
	"SYMMETRIC_HEXATONIC": {"WHOLE_TONE", "PROMETHEUS", "AUGMENTED"},
}

// Ids — 全部 45 个唯一调式结构 ID（定义序）。
func Ids() []string {
	out := make([]string, 0, len(data.ScaleModes))
	for index := range data.ScaleModes {
		out = append(out, data.ScaleModes[index].Id)
	}
	return out
}

// GroupOf — 调式 ID（兼容 63 档案 ID 与别名）所属的全部组键（无组返回空）。
func GroupOf(modeOrProfileId string) []string {
	canonical, err := ResolveScaleModeId(modeOrProfileId)
	if err != nil {
		return []string{}
	}
	out := []string{}
	keys := make([]string, 0, len(Groups))
	for key := range Groups {
		keys = append(keys, key)
	}
	sortStrings(keys)
	for _, key := range keys {
		for _, id := range Groups[key] {
			if id == canonical {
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
