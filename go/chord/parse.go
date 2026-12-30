package chord

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/guohub8080/music12/go/v6/chordformula"
	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/interval"
	"github.com/guohub8080/music12/go/v6/note"
)

// ParsedChordKind — 符号解析语义分类（spec/04 §9.2）。
type ParsedChordKind string

const (
	KindChord   ParsedChordKind = "chord"
	KindPower   ParsedChordKind = "power"
	KindNoChord ParsedChordKind = "no_chord"
	KindUnknown ParsedChordKind = "unknown"
)

// ParsedChordSymbol — 四阶段和弦符号解析结果（spec/04 §9.2）。
type ParsedChordSymbol struct {
	Raw            string             `json:"raw"`
	Kind           ParsedChordKind    `json:"kind"`
	RootStep       *string            `json:"rootStep"`
	RootAlter      *int               `json:"rootAlter"`
	RootPianoKeyId *int               `json:"rootPianoKeyId"`
	BassStep       *string            `json:"bassStep"`
	BassAlter      *int               `json:"bassAlter"`
	BassPianoKeyId *int               `json:"bassPianoKeyId"`
	SkeletonId     *SkeletonId        `json:"skeletonId"`
	Decorations    TransformPanel     `json:"decorations"`
	FormulaId      *string            `json:"formulaId"`
	Transforms     []data.TransformKV `json:"transforms"`
	IntervalPanel  map[int]string     `json:"intervalPanel"`
	PianoKeyIds    []int              `json:"pianoKeyIds"`
	Dialect        string             `json:"dialect"`
}

var naturalDegreeSemitones = map[int]int{
	1: 0, 2: 2, 3: 4, 4: 5, 5: 7, 6: 9, 7: 11,
	8: 0, 9: 2, 10: 4, 11: 5, 12: 7, 13: 9,
}

var harteShorthands = map[string]map[int]string{
	"maj":      {3: "maj", 5: "p"},
	"min":      {3: "min", 5: "p"},
	"dim":      {3: "min", 5: "dim"},
	"aug":      {3: "maj", 5: "aug"},
	"sus2":     {2: "maj", 5: "p"},
	"sus4":     {4: "p", 5: "p"},
	"sus":      {4: "p", 5: "p"},
	"maj6":     {3: "maj", 5: "p", 6: "maj"},
	"min6":     {3: "min", 5: "p", 6: "maj"},
	"7":        {3: "maj", 5: "p", 7: "min"},
	"maj7":     {3: "maj", 5: "p", 7: "maj"},
	"min7":     {3: "min", 5: "p", 7: "min"},
	"dim7":     {3: "min", 5: "dim", 7: "dim"},
	"hdim7":    {3: "min", 5: "dim", 7: "min"},
	"halfdim7": {3: "min", 5: "dim", 7: "min"},
	"minmaj7":  {3: "min", 5: "p", 7: "maj"},
	"aug7":     {3: "maj", 5: "aug", 7: "min"},
	"9":        {3: "maj", 5: "p", 7: "min", 9: "maj"},
	"maj9":     {3: "maj", 5: "p", 7: "maj", 9: "maj"},
	"min9":     {3: "min", 5: "p", 7: "min", 9: "maj"},
	"minmaj9":  {3: "min", 5: "p", 7: "maj", 9: "maj"},
	"11":       {3: "maj", 5: "p", 7: "min", 9: "maj", 11: "p"},
	"maj11":    {3: "maj", 5: "p", 7: "maj", 9: "maj", 11: "p"},
	"min11":    {3: "min", 5: "p", 7: "min", 9: "maj", 11: "p"},
	"minmaj11": {3: "min", 5: "p", 7: "maj", 9: "maj", 11: "p"},
	"13":       {3: "maj", 5: "p", 7: "min", 9: "maj", 11: "p", 13: "maj"},
	"maj13":    {3: "maj", 5: "p", 7: "maj", 9: "maj", 11: "p", 13: "maj"},
	"min13":    {3: "min", 5: "p", 7: "min", 9: "maj", 11: "p", 13: "maj"},
	"minmaj13": {3: "min", 5: "p", 7: "maj", 9: "maj", 11: "p", 13: "maj"},
}

type basePrefixRule struct {
	prefixes         []string
	panel            map[int]string
	fallbackSkeleton SkeletonId
	guard            func(rest string) bool
}

func isAsciiLetter(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func notFollowedByLetters(rest string) bool {
	return len(rest) == 0 || !isAsciiLetter(rest[0])
}

var (
	reNoChord          = regexp.MustCompile(`^(?i)(N|NC|N\.C\.?)$`)
	reUnknownSentinel  = regexp.MustCompile(`^(?i)X$`)
	reAfterDoubleSharp = regexp.MustCompile(`^(5|9|11|13)\b`)
	reSlashBeforeMin   = regexp.MustCompile(`^(?i)(m|min|-)$`)
	reSlashAfterMaj    = regexp.MustCompile(`^(maj|ma|M|Δ|∆|\^)`)
	reHarteDesc        = regexp.MustCompile(`^([^(]*?)(?:\(([^)]+)\))?$`)
	reHarteOmit        = regexp.MustCompile(`^[#b♯♭]*(\d+)$`)
	reHarteDeg         = regexp.MustCompile(`^([#♯b♭]{0,2})(\d+)$`)
	reHarteBassDeg     = regexp.MustCompile(`^([b♭#♯]{0,2})(1[0-3]|[1-9])$`)
	rePopAlt           = regexp.MustCompile(`(?i)^7?alt$`)
	rePopParenAlt      = regexp.MustCompile(`(?i)\(alt\)`)
	reFormulaRest      = regexp.MustCompile(`^(?:[#b+-]\d|\(|add|omit|no|sus)`)
	reMajGuard         = regexp.MustCompile(`^(7|9|11|13)`)
	reMGuard           = regexp.MustCompile(`^(7|9|11|13|[a-z])`)
	reMinRest          = regexp.MustCompile(`^(add|omit|no|sus)`)
	reDashGuard        = regexp.MustCompile(`^(5|9|11|13)\b`)
	reMaj7Token        = regexp.MustCompile(`^(maj7|Maj7|M7|Ma7|Δ7|Δ|\^7|\^)$`)
	reOmitToken        = regexp.MustCompile(`(?i)^(?:omit|no)(\d+)$`)
	reAddToken         = regexp.MustCompile(`(?i)^add([#b+-]?)(\d+)$`)
	reAltToken         = regexp.MustCompile(`^([#b+-])(\d+)$`)
	rePostAltToken     = regexp.MustCompile(`^(\d+)([#b+-])$`)
	reNatExtToken      = regexp.MustCompile(`^(2|4|6|9|11|13)$`)
	reDigitsOnly       = regexp.MustCompile(`^\d+$`)
	reSignDigits       = regexp.MustCompile(`^[#b+-]\d+$`)
	reSplitInner       = regexp.MustCompile(`[,;\s]+`)
	reTokenStream      = regexp.MustCompile(`^(7?alt\b|sus2|sus4|sus|maj7|Maj7|Ma7|M7|Δ7|Δ|\^7|\^|(?:omit|no)\d+|add[#b+-]?\d+|[#b+-](?:11|13|[2-9])|(?:11|13|[2-9])[#b+-]|11|13|2|4|6|9|\+)`)
)

var popBaseRules = []basePrefixRule{
	// 小大七家族
	{
		prefixes:         []string{"minmaj13", "m/maj13", "mmaj13", "mM13", "mΔ13"},
		panel:            map[int]string{3: "min", 5: "p", 7: "maj", 9: "maj", 11: "p", 13: "maj"},
		fallbackSkeleton: SkeletonMinMaj7,
	},
	{
		prefixes:         []string{"minmaj11", "m/maj11", "mmaj11", "mM11", "mΔ11"},
		panel:            map[int]string{3: "min", 5: "p", 7: "maj", 9: "maj", 11: "p"},
		fallbackSkeleton: SkeletonMinMaj7,
	},
	{
		prefixes:         []string{"minmaj9", "m/maj9", "mmaj9", "mM9", "mΔ9"},
		panel:            map[int]string{3: "min", 5: "p", 7: "maj", 9: "maj"},
		fallbackSkeleton: SkeletonMinMaj7,
	},
	{
		prefixes: []string{
			"minmaj7", "m/maj7", "m/ma7", "m/M7", "mmaj7", "mM7",
			"-maj7", "-M7", "-Δ7", "mΔ7", "mΔ",
			"min(maj7)", "m(maj7)", "m(M7)", "-(maj7)", "-(M7)",
		},
		panel:            map[int]string{3: "min", 5: "p", 7: "maj"},
		fallbackSkeleton: SkeletonMinMaj7,
	},
	// 半减七与减七
	{
		prefixes:         []string{"halfdim7", "hdim7", "ø7", "Ø7", "ø", "Ø"},
		panel:            map[int]string{3: "min", 5: "dim", 7: "min"},
		fallbackSkeleton: SkeletonHalfDim7,
	},
	{
		prefixes:         []string{"dim7", "°7", "º7", "o7"},
		panel:            map[int]string{3: "min", 5: "dim", 7: "dim"},
		fallbackSkeleton: SkeletonDim7,
	},
	// 增大七与增属七
	{
		prefixes:         []string{"augmaj7", "+maj7", "+M7", "+Δ7", "+Δ"},
		panel:            map[int]string{3: "maj", 5: "aug", 7: "maj"},
		fallbackSkeleton: SkeletonMaj7,
	},
	{
		prefixes:         []string{"aug7", "+7"},
		panel:            map[int]string{3: "maj", 5: "aug", 7: "min"},
		fallbackSkeleton: SkeletonDom7,
	},
	// 大七/九/十一/十三系
	{
		prefixes:         []string{"maj13", "Maj13", "Ma13", "M13", "Δ13", "^13"},
		panel:            map[int]string{3: "maj", 5: "p", 7: "maj", 9: "maj", 11: "p", 13: "maj"},
		fallbackSkeleton: SkeletonMaj7,
	},
	{
		prefixes:         []string{"maj11", "Maj11", "Ma11", "M11", "Δ11", "^11"},
		panel:            map[int]string{3: "maj", 5: "p", 7: "maj", 9: "maj", 11: "p"},
		fallbackSkeleton: SkeletonMaj7,
	},
	{
		prefixes:         []string{"maj9", "Maj9", "Ma9", "M9", "Δ9", "^9"},
		panel:            map[int]string{3: "maj", 5: "p", 7: "maj", 9: "maj"},
		fallbackSkeleton: SkeletonMaj7,
	},
	{
		prefixes:         []string{"maj7", "Maj7", "Ma7", "M7", "Δ7", "^7", "Δ", "^"},
		panel:            map[int]string{3: "maj", 5: "p", 7: "maj"},
		fallbackSkeleton: SkeletonMaj7,
	},
	// 小七/九/十一/十三与小六系
	{
		prefixes:         []string{"min13", "mi13", "m13", "-13"},
		panel:            map[int]string{3: "min", 5: "p", 7: "min", 9: "maj", 11: "p", 13: "maj"},
		fallbackSkeleton: SkeletonMin7,
	},
	{
		prefixes:         []string{"min11", "mi11", "m11", "-11"},
		panel:            map[int]string{3: "min", 5: "p", 7: "min", 9: "maj", 11: "p"},
		fallbackSkeleton: SkeletonMin7,
	},
	{
		prefixes:         []string{"min9", "mi9", "m9", "-9"},
		panel:            map[int]string{3: "min", 5: "p", 7: "min", 9: "maj"},
		fallbackSkeleton: SkeletonMin7,
	},
	{
		prefixes:         []string{"min7", "mi7", "m7", "-7"},
		panel:            map[int]string{3: "min", 5: "p", 7: "min"},
		fallbackSkeleton: SkeletonMin7,
	},
	{
		prefixes:         []string{"min6/9", "min69", "min6add9", "min3add6add9", "m6/9", "m69", "-6/9", "-69"},
		panel:            map[int]string{3: "min", 5: "p", 6: "maj", 9: "maj"},
		fallbackSkeleton: SkeletonMin6,
	},
	{
		prefixes:         []string{"min6", "min3add6", "m6", "-6"},
		panel:            map[int]string{3: "min", 5: "p", 6: "maj"},
		fallbackSkeleton: SkeletonMin6,
	},
	// 属七/九/十一/十三与大六系
	{
		prefixes:         []string{"dom13", "13"},
		panel:            map[int]string{3: "maj", 5: "p", 7: "min", 9: "maj", 11: "p", 13: "maj"},
		fallbackSkeleton: SkeletonDom7,
	},
	{
		prefixes:         []string{"dom11", "11"},
		panel:            map[int]string{3: "maj", 5: "p", 7: "min", 9: "maj", 11: "p"},
		fallbackSkeleton: SkeletonDom7,
	},
	{
		prefixes:         []string{"dom9", "9"},
		panel:            map[int]string{3: "maj", 5: "p", 7: "min", 9: "maj"},
		fallbackSkeleton: SkeletonDom7,
	},
	{
		prefixes:         []string{"dom7", "7"},
		panel:            map[int]string{3: "maj", 5: "p", 7: "min"},
		fallbackSkeleton: SkeletonDom7,
	},
	{
		prefixes:         []string{"maj6/9", "maj69", "maj6add9", "maj3add6add9", "6/9", "69"},
		panel:            map[int]string{3: "maj", 5: "p", 6: "maj", 9: "maj"},
		fallbackSkeleton: SkeletonMaj6,
	},
	{
		prefixes:         []string{"maj6", "maj3add6", "6"},
		panel:            map[int]string{3: "maj", 5: "p", 6: "maj"},
		fallbackSkeleton: SkeletonMaj6,
	},
	// 挂留与基础三和弦
	{
		prefixes:         []string{"sus2"},
		panel:            map[int]string{2: "maj", 5: "p"},
		fallbackSkeleton: SkeletonSus2,
	},
	{
		prefixes:         []string{"sus4", "sus"},
		panel:            map[int]string{4: "p", 5: "p"},
		fallbackSkeleton: SkeletonSus4,
		guard:            func(rest string) bool { return !strings.HasPrefix(rest, "2") },
	},
	{
		prefixes:         []string{"dim3", "dim", "°", "º"},
		panel:            map[int]string{3: "min", 5: "dim"},
		fallbackSkeleton: SkeletonDim3,
	},
	{
		prefixes:         []string{"o"},
		panel:            map[int]string{3: "min", 5: "dim"},
		fallbackSkeleton: SkeletonDim3,
		guard:            func(rest string) bool { return !strings.HasPrefix(rest, "mit") },
	},
	{
		prefixes:         []string{"aug3", "aug", "+"},
		panel:            map[int]string{3: "maj", 5: "aug"},
		fallbackSkeleton: SkeletonAug3,
	},
	{
		prefixes:         []string{"maj3", "major", "Major", "Maj", "maj"},
		panel:            map[int]string{3: "maj", 5: "p"},
		fallbackSkeleton: SkeletonMaj3,
		guard:            func(rest string) bool { return !reMajGuard.MatchString(rest) },
	},
	{
		prefixes:         []string{"Ma", "M"},
		panel:            map[int]string{3: "maj", 5: "p"},
		fallbackSkeleton: SkeletonMaj3,
		guard:            func(rest string) bool { return !reMGuard.MatchString(rest) },
	},
	{
		prefixes:         []string{"min3", "minor", "Minor", "Min", "min", "mi"},
		panel:            map[int]string{3: "min", 5: "p"},
		fallbackSkeleton: SkeletonMin3,
		guard:            func(rest string) bool { return notFollowedByLetters(rest) || reMinRest.MatchString(rest) },
	},
	{
		prefixes:         []string{"m"},
		panel:            map[int]string{3: "min", 5: "p"},
		fallbackSkeleton: SkeletonMin3,
		guard: func(rest string) bool {
			return !strings.HasPrefix(rest, "aj") &&
				!strings.HasPrefix(rest, "in") &&
				(notFollowedByLetters(rest) || reMinRest.MatchString(rest))
		},
	},
	{
		prefixes:         []string{"-"},
		panel:            map[int]string{3: "min", 5: "p"},
		fallbackSkeleton: SkeletonMin3,
		guard:            func(rest string) bool { return !reDashGuard.MatchString(rest) },
	},
}

var formulaIdsDesc []string

func init() {
	formulaIdsDesc = make([]string, len(data.ChordFormulas))
	for i := range data.ChordFormulas {
		formulaIdsDesc[i] = data.ChordFormulas[i].Id
	}
	sort.Slice(formulaIdsDesc, func(i, j int) bool {
		if len(formulaIdsDesc[i]) != len(formulaIdsDesc[j]) {
			return len(formulaIdsDesc[i]) > len(formulaIdsDesc[j])
		}
		return formulaIdsDesc[i] < formulaIdsDesc[j]
	})
}

func mapDegreeAlterToInterval(degree int, alterDelta int) (string, error) {
	std := DefaultChordDegreeInterval(degree)
	if alterDelta == 0 {
		return std, nil
	}
	if std == "maj" {
		switch alterDelta {
		case 1:
			return "aug", nil
		case 2:
			return "aug+", nil
		case -1:
			return "min", nil
		case -2:
			return "dim", nil
		}
	} else {
		switch alterDelta {
		case 1:
			return "aug", nil
		case 2:
			return "aug+", nil
		case -1:
			return "dim", nil
		case -2:
			return "dim-", nil
		}
	}
	return "", fmt.Errorf("Unsupported interval alteration (%d) on degree %d.", alterDelta, degree)
}

type notePrefixParse struct {
	step       string
	alter      int
	pianoKeyId int
	rest       string
}

func parseNotePrefix(str string, requireFullConsume bool) (notePrefixParse, error) {
	runes := []rune(str)
	if len(runes) == 0 || runes[0] < 'A' || runes[0] > 'G' {
		return notePrefixParse{}, fmt.Errorf("Invalid note step in chord symbol: %q.", str)
	}
	step := string(runes[0])
	idx := 1
	alter := 0
	dir := 0

	for idx < len(runes) {
		ch := runes[idx]
		switch ch {
		case '𝄪', 'x':
			if dir == -1 || alter+2 > 2 {
				if !requireFullConsume && dir != -1 && alter == 2 {
					goto done
				}
				return notePrefixParse{}, fmt.Errorf("Note accidental exceeds |alter| <= 2 in %q.", str)
			}
			dir = 1
			alter += 2
			idx++
		case '𝄫':
			if dir == 1 || alter-2 < -2 {
				if !requireFullConsume && dir != 1 && alter == -2 {
					goto done
				}
				return notePrefixParse{}, fmt.Errorf("Note accidental exceeds |alter| <= 2 in %q.", str)
			}
			dir = -1
			alter -= 2
			idx++
		case '#', '♯':
			if dir == -1 {
				goto done
			}
			if alter == 2 {
				after := string(runes[idx+1:])
				if !requireFullConsume && reAfterDoubleSharp.MatchString(after) {
					goto done
				}
				return notePrefixParse{}, fmt.Errorf("Note accidental exceeds |alter| <= 2 in %q.", str)
			}
			dir = 1
			alter++
			idx++
		case 'b', '♭':
			if dir == 1 {
				goto done
			}
			if alter == -2 {
				after := string(runes[idx+1:])
				if !requireFullConsume && reAfterDoubleSharp.MatchString(after) {
					goto done
				}
				return notePrefixParse{}, fmt.Errorf("Note accidental exceeds |alter| <= 2 in %q.", str)
			}
			dir = -1
			alter--
			idx++
		default:
			goto done
		}
	}

done:
	if requireFullConsume && idx != len(runes) {
		return notePrefixParse{}, fmt.Errorf("Invalid slash bass note: %q.", str)
	}
	n, err := note.NewNote(step, alter, 5)
	if err != nil {
		return notePrefixParse{}, err
	}
	return notePrefixParse{
		step:       step,
		alter:      alter,
		pianoKeyId: n.PianoKeyId(),
		rest:       string(runes[idx:]),
	}, nil
}

func splitDescriptorAndBass(rest string, isHarte bool) (string, *string, error) {
	var slashIndices []int
	for i := 0; i < len(rest); i++ {
		if rest[i] != '/' {
			continue
		}
		if !isHarte {
			prevChar := byte(0)
			if i > 0 {
				prevChar = rest[i-1]
			}
			after := rest[i+1:]
			if prevChar == '6' && strings.HasPrefix(after, "9") {
				continue
			}
			before := rest[:i]
			if reSlashBeforeMin.MatchString(before) && reSlashAfterMaj.MatchString(after) {
				continue
			}
		}
		slashIndices = append(slashIndices, i)
	}
	if len(slashIndices) > 1 {
		return "", nil, fmt.Errorf("Multiple slash bass delimiters in %q.", rest)
	}
	if len(slashIndices) == 0 {
		return rest, nil, nil
	}
	splitAt := slashIndices[0]
	descriptor := rest[:splitAt]
	bassRaw := rest[splitAt+1:]
	if bassRaw == "" {
		return "", nil, fmt.Errorf("Trailing '/' with empty bass note.")
	}
	return descriptor, &bassRaw, nil
}

func checkParentheses(s string) error {
	depth := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '(' {
			if i+1 < len(s) && s[i+1] == ')' {
				return fmt.Errorf(`Empty parentheses "()" in chord descriptor %q.`, s)
			}
			depth++
		} else if s[i] == ')' {
			depth--
			if depth < 0 {
				return fmt.Errorf(`Unmatched ")" in chord descriptor %q.`, s)
			}
		}
	}
	if depth != 0 {
		return fmt.Errorf(`Unclosed "(" in chord descriptor %q.`, s)
	}
	return nil
}

func computePianoKeyIdsFromPanel(rootPianoKeyId int, panel map[int]string) []int {
	ids := []int{rootPianoKeyId}
	for _, deg := range ChordDegrees {
		itv := panel[deg]
		if itv == "" {
			continue
		}
		iv, err := interval.NewInterval(itv, deg)
		if err != nil {
			continue
		}
		ids = append(ids, ((rootPianoKeyId+iv.SemitoneGap)%12+12)%12)
	}
	return uniqInts(ids)
}

// DecorationsToTransformKVs — 将规范装饰面板转为 TransformKV 切片（omit / sharp / flat / add）。
func DecorationsToTransformKVs(decorations TransformPanel) []data.TransformKV {
	var omits, sharps, flats, adds []int
	for _, deg := range ChordDegrees {
		val := decorations[deg]
		if val == "" {
			continue
		}
		if val == "omit" {
			omits = append(omits, deg)
			continue
		}
		std := DefaultChordDegreeInterval(deg)
		if val == std {
			adds = append(adds, deg)
		} else if val == "aug" || val == "aug+" {
			sharps = append(sharps, deg)
		} else {
			flats = append(flats, deg)
		}
	}
	var out []data.TransformKV
	if len(omits) > 0 {
		out = append(out, data.TransformKV{Key: "omit", Value: omits})
	}
	if len(sharps) > 0 {
		out = append(out, data.TransformKV{Key: "sharp", Value: sharps})
	}
	if len(flats) > 0 {
		out = append(out, data.TransformKV{Key: "flat", Value: flats})
	}
	if len(adds) > 0 {
		out = append(out, data.TransformKV{Key: "add", Value: adds})
	}
	return out
}

func isPurePowerPanel(panel map[int]string) bool {
	if panel[5] != "p" {
		return false
	}
	for _, deg := range ChordDegrees {
		if deg != 5 && panel[deg] != "" {
			return false
		}
	}
	return true
}

func hasAnyChordDegree(panel map[int]string) bool {
	for _, deg := range ChordDegrees {
		if panel[deg] != "" {
			return true
		}
	}
	return false
}

func parseHarteDescriptor(descriptor string) (ParsedChordKind, map[int]string, SkeletonId, error) {
	if err := checkParentheses(descriptor); err != nil {
		return "", nil, "", err
	}
	trimmed := strings.TrimSpace(descriptor)
	match := reHarteDesc.FindStringSubmatch(trimmed)
	if match == nil {
		return "", nil, "", fmt.Errorf("Invalid Harte chord descriptor: %q.", descriptor)
	}
	shorthand := strings.TrimSpace(match[1])
	degListStr := match[2]
	hasDegList := strings.Contains(trimmed, "(")

	if shorthand == "" && !hasDegList {
		return "", nil, "", fmt.Errorf("Empty Harte chord descriptor after ':'.")
	}

	panel := map[int]string{}
	isUnisonOnly := false

	switch {
	case shorthand == "1":
		isUnisonOnly = true
	case shorthand == "5":
		panel[5] = "p"
	case shorthand != "":
		base, ok := harteShorthands[shorthand]
		if !ok {
			return "", nil, "", fmt.Errorf("Unknown Harte shorthand: %q.", shorthand)
		}
		for deg, itv := range base {
			panel[deg] = itv
		}
	}

	if hasDegList {
		seen := map[int]string{}
		tokens := strings.Split(degListStr, ",")
		for _, rawTok := range tokens {
			tok := strings.TrimSpace(rawTok)
			if tok == "" {
				return "", nil, "", fmt.Errorf("Empty degree item in Harte \"(%s)\".", degListStr)
			}
			if strings.HasPrefix(tok, "*") {
				omitMatch := reHarteOmit.FindStringSubmatch(tok[1:])
				if omitMatch == nil {
					return "", nil, "", fmt.Errorf("Invalid Harte omit token: %q.", tok)
				}
				d, _ := strconv.Atoi(omitMatch[1])
				if d == 1 {
					return "", nil, "", fmt.Errorf("Cannot omit root degree 1.")
				}
				if !validDegreeSet[d] {
					return "", nil, "", fmt.Errorf("Invalid omit degree %d in %q.", d, tok)
				}
				if prev, ok := seen[d]; ok && prev != "omit" {
					return "", nil, "", fmt.Errorf("Conflicting degree %d in \"(%s)\".", d, degListStr)
				}
				seen[d] = "omit"
				delete(panel, d)
			} else {
				degMatch := reHarteDeg.FindStringSubmatch(tok)
				if degMatch == nil {
					return "", nil, "", fmt.Errorf("Invalid Harte degree token: %q.", tok)
				}
				accStr, dStr := degMatch[1], degMatch[2]
				d, _ := strconv.Atoi(dStr)
				delta := 0
				for _, r := range accStr {
					if r == '#' || r == '♯' {
						delta++
					} else {
						delta--
					}
				}
				if d == 1 {
					if delta != 0 {
						return "", nil, "", fmt.Errorf("Root degree 1 cannot be altered: %q.", tok)
					}
					continue
				}
				if !validDegreeSet[d] {
					return "", nil, "", fmt.Errorf("Unsupported Harte degree: %d.", d)
				}
				itv, err := mapDegreeAlterToInterval(d, delta)
				if err != nil {
					return "", nil, "", err
				}
				if prev, ok := seen[d]; ok && prev != itv {
					return "", nil, "", fmt.Errorf("Conflicting alterations on degree %d.", d)
				}
				seen[d] = itv
				panel[d] = itv
				isUnisonOnly = false
			}
		}
	}

	if isUnisonOnly {
		return "", nil, "", fmt.Errorf("Single unison degree '1' is not a chord.")
	}
	if isPurePowerPanel(panel) {
		return KindPower, panel, SkeletonMaj3, nil
	}
	if !hasAnyChordDegree(panel) {
		return "", nil, "", fmt.Errorf("No intervals remain in Harte descriptor %q.", descriptor)
	}
	fallback := SkeletonMaj3
	if shorthand == "min" || strings.HasPrefix(shorthand, "min") {
		fallback = SkeletonMin3
	}
	return KindChord, panel, fallback, nil
}

func startsWithAltToken(slice string) bool {
	lower := strings.ToLower(slice)
	rest := ""
	if strings.HasPrefix(lower, "7alt") {
		rest = lower[4:]
	} else if strings.HasPrefix(lower, "alt") {
		rest = lower[3:]
	} else {
		return false
	}
	return len(rest) == 0 || !(rest[0] >= 'a' && rest[0] <= 'z')
}

func applySingleModifierToken(token string, panel map[int]string, modifiedDegrees map[int]string, rawSymbol string) error {
	if rePopAlt.MatchString(token) {
		return fmt.Errorf("Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.")
	}
	if token == "sus2" {
		delete(panel, 3)
		panel[2] = "maj"
		return nil
	}
	if token == "sus4" || token == "sus" {
		delete(panel, 3)
		panel[4] = "p"
		return nil
	}
	if reMaj7Token.MatchString(token) {
		if prev, ok := modifiedDegrees[7]; ok && prev != "maj" {
			return fmt.Errorf("Conflicting 7th modifiers in %q.", rawSymbol)
		}
		modifiedDegrees[7] = "maj"
		panel[7] = "maj"
		return nil
	}
	if m := reOmitToken.FindStringSubmatch(token); m != nil {
		d, _ := strconv.Atoi(m[1])
		if d == 1 {
			return fmt.Errorf("Cannot omit root degree 1.")
		}
		if !validDegreeSet[d] {
			return fmt.Errorf("Cannot omit unsupported degree %d in %q.", d, rawSymbol)
		}
		if prev, ok := modifiedDegrees[d]; ok && prev != "omit" {
			return fmt.Errorf("Conflicting modifier and omit on degree %d in %q.", d, rawSymbol)
		}
		modifiedDegrees[d] = "omit"
		delete(panel, d)
		return nil
	}
	if m := reAddToken.FindStringSubmatch(token); m != nil {
		acc, dStr := m[1], m[2]
		d, _ := strconv.Atoi(dStr)
		if !validDegreeSet[d] {
			return fmt.Errorf("Invalid add degree %d in %q.", d, rawSymbol)
		}
		delta := 0
		if acc == "#" || acc == "+" {
			delta = 1
		} else if acc == "b" || acc == "-" {
			delta = -1
		}
		itv, err := mapDegreeAlterToInterval(d, delta)
		if err != nil {
			return err
		}
		if d == 3 && panel[3] != "" && panel[3] != itv {
			return fmt.Errorf("Conflicting third quality in %q.", rawSymbol)
		}
		if prev, ok := modifiedDegrees[d]; ok && prev != itv {
			return fmt.Errorf("Conflicting modifiers on degree %d in %q.", d, rawSymbol)
		}
		modifiedDegrees[d] = itv
		panel[d] = itv
		return nil
	}
	if token == "+" {
		if prev, ok := modifiedDegrees[5]; ok && prev != "aug" {
			return fmt.Errorf("Conflicting 5th alterations in %q.", rawSymbol)
		}
		modifiedDegrees[5] = "aug"
		panel[5] = "aug"
		return nil
	}
	if m := reAltToken.FindStringSubmatch(token); m != nil {
		acc, dStr := m[1], m[2]
		d, _ := strconv.Atoi(dStr)
		if !validDegreeSet[d] {
			return fmt.Errorf("Unsupported altered degree %q in %q.", token, rawSymbol)
		}
		delta := -1
		if acc == "#" || acc == "+" {
			delta = 1
		}
		itv, err := mapDegreeAlterToInterval(d, delta)
		if err != nil {
			return err
		}
		if prev, ok := modifiedDegrees[d]; ok && prev != itv {
			return fmt.Errorf("Conflicting alterations on degree %d in %q.", d, rawSymbol)
		}
		modifiedDegrees[d] = itv
		panel[d] = itv
		return nil
	}
	if m := rePostAltToken.FindStringSubmatch(token); m != nil {
		dStr, acc := m[1], m[2]
		d, _ := strconv.Atoi(dStr)
		if !validDegreeSet[d] {
			return fmt.Errorf("Unsupported altered degree %q in %q.", token, rawSymbol)
		}
		delta := -1
		if acc == "#" || acc == "+" {
			delta = 1
		}
		itv, err := mapDegreeAlterToInterval(d, delta)
		if err != nil {
			return err
		}
		if prev, ok := modifiedDegrees[d]; ok && prev != itv {
			return fmt.Errorf("Conflicting alterations on degree %d in %q.", d, rawSymbol)
		}
		modifiedDegrees[d] = itv
		panel[d] = itv
		return nil
	}
	if m := reNatExtToken.FindStringSubmatch(token); m != nil {
		d, _ := strconv.Atoi(m[1])
		itv := DefaultChordDegreeInterval(d)
		if prev, ok := modifiedDegrees[d]; ok && prev != itv {
			return fmt.Errorf("Conflicting modifiers on degree %d in %q.", d, rawSymbol)
		}
		modifiedDegrees[d] = itv
		panel[d] = itv
		return nil
	}
	return fmt.Errorf("Unrecognized chord modifier %q in %q.", token, rawSymbol)
}

func consumeContinuousModifiers(segment string, panel map[int]string, modifiedDegrees map[int]string, rawSymbol string, inheritedVerb string) (string, error) {
	verb := inheritedVerb
	if reDigitsOnly.MatchString(segment) && verb != "" {
		if err := applySingleModifierToken(verb+segment, panel, modifiedDegrees, rawSymbol); err != nil {
			return "", err
		}
		return verb, nil
	}
	if reSignDigits.MatchString(segment) && verb == "add" {
		if err := applySingleModifierToken("add"+segment, panel, modifiedDegrees, rawSymbol); err != nil {
			return "", err
		}
		return verb, nil
	}

	pos := 0
	for pos < len(segment) {
		slice := segment[pos:]
		if startsWithAltToken(slice) {
			return "", fmt.Errorf("Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.")
		}
		m := reTokenStream.FindStringSubmatch(slice)
		if m == nil {
			return "", fmt.Errorf("Unrecognized chord modifier %q at offset %d in %q.", slice, pos, rawSymbol)
		}
		tok := m[1]
		if reOmitToken.MatchString(tok) {
			verb = "omit"
		} else if strings.HasPrefix(strings.ToLower(tok), "add") {
			verb = "add"
		} else {
			verb = ""
		}
		if err := applySingleModifierToken(tok, panel, modifiedDegrees, rawSymbol); err != nil {
			return "", err
		}
		pos += len(tok)
	}
	return verb, nil
}

func parsePopDescriptor(rawDescriptor string, rawSymbol string) (ParsedChordKind, map[int]string, SkeletonId, error) {
	if err := checkParentheses(rawDescriptor); err != nil {
		return "", nil, "", err
	}
	desc := strings.TrimSpace(rawDescriptor)
	desc = strings.ReplaceAll(desc, "♯", "#")
	desc = strings.ReplaceAll(desc, "♭", "b")
	desc = strings.ReplaceAll(desc, "∆", "Δ")
	desc = strings.ReplaceAll(desc, "−", "-")
	desc = strings.ReplaceAll(desc, "–", "-")

	if rePopAlt.MatchString(desc) || rePopParenAlt.MatchString(desc) {
		return "", nil, "", fmt.Errorf("Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.")
	}
	if desc == "5" {
		return KindPower, map[int]string{5: "p"}, SkeletonMaj3, nil
	}
	if exactMeta := chordformula.LookupById(desc); exactMeta != nil {
		panel := make(map[int]string, len(exactMeta.IntervalList))
		for _, ref := range exactMeta.IntervalList {
			panel[ref.Num] = ref.Type
		}
		return KindChord, panel, SkeletonId(exactMeta.SkeletonId), nil
	}

	panel := map[int]string{}
	fallbackSkeleton := SkeletonMaj3
	cursor := 0
	matchedBase := false

	for _, fid := range formulaIdsDesc {
		if strings.HasPrefix(desc, fid) {
			rest := desc[len(fid):]
			if rest == "" || reFormulaRest.MatchString(rest) {
				meta := chordformula.LookupById(fid)
				for _, ref := range meta.IntervalList {
					panel[ref.Num] = ref.Type
				}
				fallbackSkeleton = SkeletonId(meta.SkeletonId)
				cursor = len(fid)
				matchedBase = true
				break
			}
		}
	}

	if !matchedBase {
		for _, rule := range popBaseRules {
			hitPrefix := ""
			for _, p := range rule.prefixes {
				if strings.HasPrefix(desc, p) {
					rest := desc[len(p):]
					if rule.guard == nil || rule.guard(rest) {
						hitPrefix = p
						break
					}
				}
			}
			if hitPrefix != "" {
				for deg, itv := range rule.panel {
					panel[deg] = itv
				}
				fallbackSkeleton = rule.fallbackSkeleton
				cursor = len(hitPrefix)
				matchedBase = true
				break
			}
		}
	}

	if !matchedBase {
		panel[3] = "maj"
		panel[5] = "p"
		fallbackSkeleton = SkeletonMaj3
	}

	modifiedDegrees := map[int]string{}
	tail := desc[cursor:]
	i := 0
	for i < len(tail) {
		if tail[i] == ' ' {
			i++
			continue
		}
		if tail[i] == '(' {
			relClose := strings.IndexByte(tail[i+1:], ')')
			closeIdx := i + 1 + relClose
			inner := strings.TrimSpace(tail[i+1 : closeIdx])
			parts := reSplitInner.Split(inner, -1)
			inheritedVerb := ""
			for _, rawPart := range parts {
				part := strings.TrimSpace(rawPart)
				if part == "" {
					continue
				}
				var err error
				inheritedVerb, err = consumeContinuousModifiers(part, panel, modifiedDegrees, rawSymbol, inheritedVerb)
				if err != nil {
					return "", nil, "", err
				}
			}
			i = closeIdx + 1
		} else {
			relParen := strings.IndexByte(tail[i:], '(')
			var chunk string
			if relParen == -1 {
				chunk = strings.TrimSpace(tail[i:])
				i = len(tail)
			} else {
				chunk = strings.TrimSpace(tail[i : i+relParen])
				i = i + relParen
			}
			if chunk != "" {
				if _, err := consumeContinuousModifiers(chunk, panel, modifiedDegrees, rawSymbol, ""); err != nil {
					return "", nil, "", err
				}
			}
		}
	}

	if isPurePowerPanel(panel) {
		return KindPower, panel, SkeletonMaj3, nil
	}
	if !hasAnyChordDegree(panel) {
		return "", nil, "", fmt.Errorf("No intervals remain in chord symbol %q.", rawSymbol)
	}
	return KindChord, panel, fallbackSkeleton, nil
}

// ParseChordSymbol — 四阶段组合式和弦符号解析器（Harte / Pop / Jazz / 97 ID / 哨兵，spec/04 §9）。
func ParseChordSymbol(symbol string) (ParsedChordSymbol, error) {
	raw := strings.TrimSpace(symbol)
	if raw == "" {
		return ParsedChordSymbol{}, fmt.Errorf("Empty chord symbol.")
	}

	// Stage 0: 哨兵分流
	if reNoChord.MatchString(raw) {
		return ParsedChordSymbol{
			Raw:           raw,
			Kind:          KindNoChord,
			Decorations:   TransformPanel{},
			IntervalPanel: map[int]string{},
			PianoKeyIds:   []int{},
			Dialect:       "sentinel",
		}, nil
	}
	if reUnknownSentinel.MatchString(raw) {
		return ParsedChordSymbol{
			Raw:           raw,
			Kind:          KindUnknown,
			Decorations:   TransformPanel{},
			IntervalPanel: map[int]string{},
			PianoKeyIds:   []int{},
			Dialect:       "sentinel",
		}, nil
	}

	// Stage 1: 根音与低音切分
	rootInfo, err := parseNotePrefix(raw, false)
	if err != nil {
		return ParsedChordSymbol{}, err
	}
	afterRoot := rootInfo.rest
	isHarte := strings.HasPrefix(afterRoot, ":")
	if isHarte {
		afterRoot = afterRoot[1:]
	}

	descriptor, bassRaw, err := splitDescriptorAndBass(afterRoot, isHarte)
	if err != nil {
		return ParsedChordSymbol{}, err
	}

	var bassStep *string
	var bassAlter *int
	var bassPianoKeyId *int

	if bassRaw != nil {
		trimmedBass := strings.TrimSpace(*bassRaw)
		var harteDegMatch []string
		if isHarte {
			harteDegMatch = reHarteBassDeg.FindStringSubmatch(trimmedBass)
		}
		if harteDegMatch != nil {
			accStr, degStr := harteDegMatch[1], harteDegMatch[2]
			delta := 0
			for _, r := range accStr {
				if r == '#' || r == '♯' {
					delta++
				} else {
					delta--
				}
			}
			degNum, _ := strconv.Atoi(degStr)
			baseSemi := naturalDegreeSemitones[degNum]
			pk := ((rootInfo.pianoKeyId+baseSemi+delta)%12 + 12) % 12
			bassPianoKeyId = &pk
		} else {
			bn, err := parseNotePrefix(trimmedBass, true)
			if err != nil {
				return ParsedChordSymbol{}, err
			}
			s, a, pk := bn.step, bn.alter, bn.pianoKeyId
			bassStep = &s
			bassAlter = &a
			bassPianoKeyId = &pk
		}
	}

	// Stage 2: 词法与度数面板合成
	var stageKind ParsedChordKind
	var panel map[int]string
	var fallbackSkel SkeletonId
	if isHarte {
		stageKind, panel, fallbackSkel, err = parseHarteDescriptor(descriptor)
	} else {
		stageKind, panel, fallbackSkel, err = parsePopDescriptor(descriptor, raw)
	}
	if err != nil {
		return ParsedChordSymbol{}, err
	}

	rootStep := rootInfo.step
	rootAlter := rootInfo.alter
	rootPk := rootInfo.pianoKeyId
	dialect := "pop"
	if isHarte {
		dialect = "harte"
	}

	if stageKind == KindPower {
		return ParsedChordSymbol{
			Raw:            raw,
			Kind:           KindPower,
			RootStep:       &rootStep,
			RootAlter:      &rootAlter,
			RootPianoKeyId: &rootPk,
			BassStep:       bassStep,
			BassAlter:      bassAlter,
			BassPianoKeyId: bassPianoKeyId,
			Decorations:    TransformPanel{},
			IntervalPanel:  map[int]string{5: "p"},
			PianoKeyIds:    []int{rootPk, (rootPk + 7) % 12},
			Dialect:        dialect,
		}, nil
	}

	// Stage 3: 18 骨架规范分解与内部 97 词典归约
	decomp := DecomposeIntervalPanel(panel, fallbackSkel)
	decorations := TransformPanel{}
	for _, deg := range ChordDegrees {
		if val := decomp.Decorations[deg]; val != "" {
			decorations[deg] = val
		}
	}
	var formulaId *string
	if matched := chordformula.MatchFormulaBySkeleton(decomp.SkeletonId, decorations); matched != nil {
		fid := matched.Id
		formulaId = &fid
	}
	skelCopy := decomp.SkeletonId
	return ParsedChordSymbol{
		Raw:            raw,
		Kind:           KindChord,
		RootStep:       &rootStep,
		RootAlter:      &rootAlter,
		RootPianoKeyId: &rootPk,
		BassStep:       bassStep,
		BassAlter:      bassAlter,
		BassPianoKeyId: bassPianoKeyId,
		SkeletonId:     &skelCopy,
		Decorations:    decorations,
		FormulaId:      formulaId,
		Transforms:     DecorationsToTransformKVs(decorations),
		IntervalPanel:  panel,
		PianoKeyIds:    computePianoKeyIdsFromPanel(rootPk, panel),
		Dialect:        dialect,
	}, nil
}

// ParsedChordToChord — 将 ParseChordSymbol 的结果还原为 *Chord；非 chord（power/no_chord/unknown）返回 (nil, nil)。
func ParsedChordToChord(parsed ParsedChordSymbol) (*Chord, error) {
	if parsed.Kind != KindChord || parsed.RootPianoKeyId == nil || parsed.SkeletonId == nil {
		return nil, nil
	}
	c, err := New(*parsed.RootPianoKeyId, *parsed.SkeletonId)
	if err != nil {
		return nil, err
	}
	for k, v := range parsed.Decorations {
		if v != "" {
			c.decorations[k] = v
		}
	}
	return c, nil
}

// FromSymbol — 直接由和弦符号构造 *Chord；非三度和弦（power/no_chord/unknown）返回 error。
func FromSymbol(symbol string) (*Chord, error) {
	parsed, err := ParseChordSymbol(symbol)
	if err != nil {
		return nil, err
	}
	c, err := ParsedChordToChord(parsed)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, fmt.Errorf("Cannot construct tertian Chord from symbol %q (kind=%s).", symbol, parsed.Kind)
	}
	return c, nil
}
