package main

// output.go —— CLI 的统一输出与序列化层（v6.0）。
import (
	"encoding/json"
	"flag"
	"fmt"
	"strconv"
	"strings"

	data "github.com/guohub8080/music12/go/v6/data"
	find "github.com/guohub8080/music12/go/v6/find"
	interval "github.com/guohub8080/music12/go/v6/interval"
	note "github.com/guohub8080/music12/go/v6/note"
	scalemode "github.com/guohub8080/music12/go/v6/scalemode"
)

func parseFlexible(flags *flag.FlagSet, args []string) error {
	return flags.Parse(reorderArgs(flags, args))
}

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
		flagTokens = append(flagTokens, "--")
	}
	return append(flagTokens, positionalTokens...)
}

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

func writeJSON(value any) error {
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(encoded))
	return nil
}

func newFlagSet(name string) *flag.FlagSet {
	return flag.NewFlagSet(name, flag.ContinueOnError)
}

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

func positionalString(flags *flag.FlagSet, index int, target *string) error {
	if flags.NArg() <= index {
		return nil
	}
	*target = flags.Arg(index)
	return nil
}

func positionalList(flags *flag.FlagSet, index int, target *string) error {
	if flags.NArg() <= index {
		return nil
	}
	*target = flags.Arg(index)
	return nil
}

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
		if err != nil || parsed < -2 || parsed > 9 {
			return "", 0, 0, false
		}
		octave = parsed
	}
	return step, alter, octave, true
}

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

func parseFloatList(raw string) ([]float64, error) {
	if raw == "" {
		return []float64{}, nil
	}
	parts := strings.Split(raw, ",")
	numbers := make([]float64, 0, len(parts))
	for _, part := range parts {
		number, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return nil, fmt.Errorf("无法解析浮点列表 %q: %w", raw, err)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}

// parsePianoKeyTokenList 解析 "0,4,7" 或 "C,E,G" 混合 pianoKeyId/单字母符号列表。
func parsePianoKeyTokenList(raw string) []any {
	if strings.TrimSpace(raw) == "" {
		return []any{}
	}
	parts := strings.Split(raw, ",")
	out := make([]any, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		if n, err := strconv.Atoi(trimmed); err == nil {
			out = append(out, n)
		} else {
			out = append(out, trimmed)
		}
	}
	return out
}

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

func parseScaleScopes(raw string) []find.ScaleScope {
	tags := parseTagList(raw)
	if len(tags) == 0 {
		return nil
	}
	out := make([]find.ScaleScope, len(tags))
	for i, tag := range tags {
		out[i] = find.ScaleScope(tag)
	}
	return out
}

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

func chordFindReadingToMap(finding find.ChordFindResult) map[string]any {
	return map[string]any{
		"type":               finding.Type,
		"rootPianoKeyId":     finding.RootPianoKeyId,
		"rootPianoKeySymbol": finding.RootPianoKeySymbol,
		"bassPianoKeyId":     finding.BassPianoKeyId,
		"isRootPosition":     finding.IsRootPosition,
		"isInversion":        finding.IsInversion,
		"chordName":          finding.ChordName,
		"formulaId":          finding.FormulaId,
		"scoreDisplay":       finding.ScoreDisplay,
		"transform":          finding.Transform,
		"cost":               finding.Cost,
		"tier":               finding.Tier,
		"isExact":            finding.IsExact,
		"isChordFormula":     finding.IsChordFormula,
		"cnName":             finding.CnName,
	}
}

func findReadings(results []find.FindResult) []map[string]any {
	readings := make([]map[string]any, 0, len(results))
	for _, finding := range results {
		if finding.Type == "pcset" {
			readings = append(readings, map[string]any{
				"type":  "pcset",
				"pcset": finding.Pcset,
			})
			continue
		}
		readings = append(readings, chordFindReadingToMap(finding.ChordFindResult))
	}
	return readings
}

func chordFindReadings(results []find.ChordFindResult) []map[string]any {
	readings := make([]map[string]any, 0, len(results))
	for _, finding := range results {
		readings = append(readings, chordFindReadingToMap(finding))
	}
	return readings
}

func modeToMap(modeMeta *data.ScaleModeData) map[string]any {
	return map[string]any{
		"id":                modeMeta.Id,
		"cnName":            modeMeta.CnName,
		"tonicQuality":      modeMeta.TonicQuality,
		"notesNum":          modeMeta.NotesNum,
		"baseKeyMask":       modeMeta.BaseKeyMask,
		"forte":             modeMeta.Forte,
		"degreeIntervals":   modeMeta.DegreeIntervals,
		"degreeSemitones":   modeMeta.DegreeSemitones,
		"semitones":         modeMeta.Semitones,
		"degreeAlterations": modeMeta.DegreeAlterations,
		"tags":              modeMeta.Tags,
		"profileIds":        modeMeta.ProfileIds,
	}
}

func allModeMetas(tags []string) []*data.ScaleModeData {
	if len(tags) == 0 {
		return scalemode.AllMetaList()
	}
	return scalemode.ByTags(tags)
}
