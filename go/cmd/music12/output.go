package main

// output.go —— CLI 的统一输出与序列化层。
//
// 序列化契约：手写 map 使用 camelCase 键；嵌套结构体（IntervalList 等）
// 直接交给 encoding/json（Go 字段名即键），保证信息完整。
import (
	"encoding/json"
	"flag"
	"fmt"
	"strconv"
	"strings"

	data "github.com/guohub8080/music12/go/v5/data"
	find "github.com/guohub8080/music12/go/v5/find"
	interval "github.com/guohub8080/music12/go/v5/interval"
	note "github.com/guohub8080/music12/go/v5/note"
	scalemode "github.com/guohub8080/music12/go/v5/scalemode"
)

// parseFlexible 允许旗标与位置参数任意顺序混排（std flag 在首个位置参数后即停止解析，
// `verb pos1 --flag` 的 --flag 会被吞）。按旗标表重排：旗标段前置、位置参数殿后，
// 带值的旗标连同值一起搬动；`--` 之后无条件按位置参数处理（负数走这条路）。
func parseFlexible(flags *flag.FlagSet, args []string) error {
	return flags.Parse(reorderArgs(flags, args))
}

// reorderArgs 把参数重排为「旗标段 + 位置段」。
func reorderArgs(flags *flag.FlagSet, args []string) []string {
	flagTokens := []string{}
	positionalTokens := []string{}
	terminated := false
	for index := 0; index < len(args); index++ {
		token := args[index]
		if terminated {
			positionalTokens = append(positionalTokens, token)
			continue
		}
		if token == "--" {
			terminated = true
			continue
		}
		if isKnownFlagToken(token, flags) {
			flagTokens = append(flagTokens, token)
			if flagTakesValue(token, flags) {
				index++
				if index < len(args) {
					flagTokens = append(flagTokens, args[index])
				}
			}
			continue
		}
		positionalTokens = append(positionalTokens, token)
	}
	if len(positionalTokens) > 0 {
		// 位置参数可能以 - 开头（负数），插入 -- 终止符防止被当成旗标解析。
		flagTokens = append(flagTokens, "--")
	}
	return append(flagTokens, positionalTokens...)
}

// isKnownFlagToken 判断 token 是否为本命令已定义的旗标（负数不算）。
func isKnownFlagToken(token string, flags *flag.FlagSet) bool {
	if !strings.HasPrefix(token, "-") || token == "-" {
		return false
	}
	if _, err := strconv.Atoi(token); err == nil {
		return false
	}
	name := strings.TrimLeft(token, "-")
	if eq := strings.Index(name, "="); eq >= 0 {
		name = name[:eq]
	}
	return flags.Lookup(name) != nil
}

// flagTakesValue 判断旗标是否消耗独立值参数（bool 旗标不消耗；--k=v 自带值）。
func flagTakesValue(token string, flags *flag.FlagSet) bool {
	if strings.Contains(token, "=") {
		return false
	}
	name := strings.TrimLeft(token, "-")
	entry := flags.Lookup(name)
	if entry == nil {
		return false
	}
	boolFlag, isBool := entry.Value.(interface{ IsBoolFlag() bool })
	return !(isBool && boolFlag.IsBoolFlag())
}

// writeJSON 统一输出：两空格缩进，结尾换行。
func writeJSON(value any) error {
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(encoded))
	return nil
}

// newFlagSet 统一错误输出前缀。
func newFlagSet(name string) *flag.FlagSet {
	return flag.NewFlagSet(name, flag.ExitOnError)
}

// === 位置参数支持层 ===
// 设计规则：主输入走位置参数，修饰项走旗标。位置参数优先于旗标默认值；
// 与显式旗标同时出现时位置参数胜出（简单、可预测）。
// 注意：负数位置参数（如 keysig alters -3）会被 flag 包当旗标名，必须写
// `music12 keysig alters -- -3`（-- 之后全部按位置参数处理）。

// positionalInt 把第 index 个位置参数写入 target（存在时覆盖旗标值）。
func positionalInt(flags *flag.FlagSet, index int, target *int) error {
	if flags.NArg() <= index {
		return nil
	}
	parsed, err := strconv.Atoi(flags.Arg(index))
	if err != nil {
		return fmt.Errorf("位置参数 %d 需要整数，得到 %q", index+1, flags.Arg(index))
	}
	*target = parsed
	return nil
}

// positionalString 把第 index 个位置参数写入 target（存在时覆盖旗标值）。
func positionalString(flags *flag.FlagSet, index int, target *string) error {
	if flags.NArg() <= index {
		return nil
	}
	*target = flags.Arg(index)
	return nil
}

// positionalList 把第 index 个位置参数（逗号分隔列表）写入 target（存在时覆盖）。
func positionalList(flags *flag.FlagSet, index int, target *string) error {
	if flags.NArg() <= index {
		return nil
	}
	*target = flags.Arg(index)
	return nil
}

// parseNoteToken 解析 "C" / "C#4" / "Db3" / "F##" 形式的音符 token。
// 返回 step（大写单字母）、alter（# 数减 b 数）、octave（缺省 4）、是否成功。
func parseNoteToken(token string) (string, int, int, bool) {
	if token == "" {
		return "", 0, 0, false
	}
	head := token[0]
	isLetterAtoG := (head >= 'A' && head <= 'G') || (head >= 'a' && head <= 'g')
	if !isLetterAtoG {
		return "", 0, 0, false
	}
	step := strings.ToUpper(token[:1])
	rest := token[1:]
	alter := 0
	for rest != "" {
		symbol := rest[0]
		if symbol == '#' {
			alter++
			rest = rest[1:]
		} else if symbol == 'b' {
			alter--
			rest = rest[1:]
		} else {
			break
		}
	}
	octave := 4
	if rest != "" {
		parsed, err := strconv.Atoi(rest)
		if err != nil || parsed < 0 || parsed > 9 {
			return "", 0, 0, false
		}
		octave = parsed
	}
	return step, alter, octave, true
}

// parseIntList 解析 "60,64,67" 形式；空串返回空切片。
func parseIntList(raw string) ([]int, error) {
	if raw == "" {
		return []int{}, nil
	}
	parts := strings.Split(raw, ",")
	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		number, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("无法解析整数列表 %q: %w", raw, err)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}

// parseTagList 解析 "dom,altered" 形式；空串返回 nil。
func parseTagList(raw string) []string {
	if raw == "" {
		return nil
	}
	tags := []string{}
	for _, part := range strings.Split(raw, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			tags = append(tags, trimmed)
		}
	}
	return tags
}

// noteToMap —— Note 实例的完整序列化。
func noteToMap(musicNote *note.Note) map[string]any {
	return map[string]any{
		"step":           musicNote.Step(),
		"alter":          musicNote.Alter(),
		"octave":         musicNote.Octave,
		"artName":        musicNote.ArtName(),
		"mathName":       musicNote.MathName(),
		"pianoKeyId":     musicNote.PianoKeyId(),
		"pianoKeySymbol": musicNote.PianoKeySymbol(),
		"pitchValue":     musicNote.PitchValue(),
		"semitone":       musicNote.Semitone(),
		"fifthValue":     musicNote.FifthValue(),
		"isBlack":        musicNote.IsBlack(),
		"isNormal":       musicNote.IsNormal(),
		"description":    musicNote.SimpleDescription(),
	}
}

// intervalToMap —— Interval 实例的完整序列化。
func intervalToMap(musicInterval *interval.Interval) map[string]any {
	return map[string]any{
		"type":                    musicInterval.Type,
		"num":                     musicInterval.Num,
		"numWithinOctave":         musicInterval.NumWithinOctave,
		"cnPrefix":                musicInterval.CnPrefix,
		"isNatural":               musicInterval.IsNatural,
		"semitoneGap":             musicInterval.SemitoneGap,
		"semitoneGapWithinOctave": musicInterval.SemitoneGapWithinOctave,
		"logicOctaveGap":          musicInterval.LogicOctaveGap,
		"factOctaveGap":           musicInterval.FactOctaveGap,
		"description":             musicInterval.SimpleDescription(),
	}
}

// findReadings —— FindResult 列表 → 读法数组（chord find / scale degree-chord 共用）。
func findReadings(results []find.FindResult) []map[string]any {
	readings := make([]map[string]any, 0, len(results))
	for _, finding := range results {
		reading := map[string]any{
			"type":           finding.Type,
			"chordName":      finding.ChordName,
			"formulaId":      finding.Entry.FormulaId,
			"scoreDisplay":   finding.Entry.ScoreDisplay,
			"transform":      finding.Entry.Transform,
			"cost":           finding.Entry.Cost,
			"tier":           finding.Entry.Tier,
			"isExact":        finding.IsExact,
			"isRootPosition": finding.IsRootPosition,
			"isChordFormula": finding.Entry.IsChordFormula,
			"cnName":         finding.Entry.CnName,
			"pcset":          finding.Pcset,
		}
		readings = append(readings, reading)
	}
	return readings
}

// modeToMap —— ScaleModeData 的完整序列化。
func modeToMap(modeMeta *data.ScaleModeData) map[string]any {
	return map[string]any{
		"id":                modeMeta.Id,
		"type":              modeMeta.Type,
		"cnName":            modeMeta.CnName,
		"forte":             modeMeta.Forte,
		"sameShapeAs":       modeMeta.SameShapeAs,
		"intervalList":      modeMeta.IntervalList,
		"semitonesList":     modeMeta.SemitonesList,
		"degreeAlterations": modeMeta.DegreeAlterations,
		"tags":              modeMeta.Tags,
	}
}

// scaleModeIdOfInstance —— ScaleInstance → 调式 ID（表驱动，无私有方法依赖）。
func scaleModeIdOfInstance(instance *data.ScaleInstance) string {
	if instance.ModeIdx >= 0 && instance.ModeIdx < len(data.ScaleModes) {
		return data.ScaleModes[instance.ModeIdx].Id
	}
	return ""
}

// instanceBrief —— ScaleInstance 的简要序列化（notes-in-all 等结果用）。
func instanceBrief(instance *data.ScaleInstance) map[string]any {
	return map[string]any{
		"scaleModeId":    scaleModeIdOfInstance(instance),
		"rootPianoKeyId": instance.PianoKeyIdRoot,
		"pianoKeyIds":    instance.PianoKeyIds,
	}
}

// allModeMetas —— 全量调式表（--tags 过滤可选）。
func allModeMetas(tags []string) []*data.ScaleModeData {
	if len(tags) == 0 {
		return scalemode.AllMetaList()
	}
	return scalemode.ByTags(tags)
}
