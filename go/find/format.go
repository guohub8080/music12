package find

import (
	"fmt"
	"sort"
	"strings"

	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/chordformula"
	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/scalemode"
)

// AccidentalPreference — 黑键拼写偏好（spec/06 §9.1）。
type AccidentalPreference string

const (
	PreferMixed          AccidentalPreference = "mixed"
	PreferSharp          AccidentalPreference = "sharp"
	PreferFlat           AccidentalPreference = "flat"
	PreferPianoKeySymbol AccidentalPreference = "pianoKeySymbol"
)

// ChordSymbolStyle — 记谱符号集（"score" | "ascii"）。
type ChordSymbolStyle string

const (
	StyleScore ChordSymbolStyle = "score"
	StyleAscii ChordSymbolStyle = "ascii"
)

// ChordQualityStyle — 大七家族质量风格（"standard"→maj7 | "short"→M7 | "jazz"→Δ7）。
type ChordQualityStyle string

const (
	QualityStandard ChordQualityStyle = "standard"
	QualityShort    ChordQualityStyle = "short"
	QualityJazz     ChordQualityStyle = "jazz"
)

// DegreeNotationSystem — 级数记谱体系（"roman" | "nashville"）。
type DegreeNotationSystem string

const (
	SystemRoman     DegreeNotationSystem = "roman"
	SystemNashville DegreeNotationSystem = "nashville"
)

// KeyContext — 调性上下文（spec/06 §9.1）。
type KeyContext struct {
	TonicPianoKeyId int    `json:"tonicPianoKeyId"`
	Mode            string `json:"mode"` // "major" | "minor"
	StaveAlters     *int   `json:"staveAlters,omitempty"`
}

// FormatChordInput — 输出层统一和弦输入结构（spec/06 §9.1）。
type FormatChordInput struct {
	RootPianoKeyId int
	SkeletonId     *chord.SkeletonId
	Decorations    chord.TransformPanel
	FormulaId      string
	IsChordFormula *bool // nil 表示 true；显式 false 表示 special-set
	CnName         string
	Transform      []data.TransformKV
	BassPianoKeyId *int
	MidiPitchList  []int
}

// ChordDisplayTarget — 全链路零胶水直通接口（spec/06 §9.1）。
// 支持直接传入：*chord.Chord、chord.Chord、FormatChordInput/*FormatChordInput、
// ChordFindResult/*ChordFindResult、FindResult/*FindResult、HashResult/*HashResult、
// NotesInChordResult/*NotesInChordResult、ChromaChordCandidate/*ChromaChordCandidate、
// SimplifiedChord/*SimplifiedChord、chord.ParsedChordSymbol/*chord.ParsedChordSymbol。
type ChordDisplayTarget interface{}

// FormatChordOptions — FormatChordSymbol 格式化选项（spec/06 §9.1）。
type FormatChordOptions struct {
	Prefer           AccidentalPreference // 默认 PreferMixed
	KeyContext       *KeyContext
	Style            ChordSymbolStyle  // 默认 StyleScore
	QualityStyle     ChordQualityStyle // 默认 QualityStandard
	IncludeTransform *bool             // 默认 true
	IncludeBass      *bool             // 默认 true
}

// SimplifiedChord — SimplifyChord 四档简化输出（spec/06 §9.2）。
type SimplifiedChord struct {
	RootPianoKeyId int                `json:"rootPianoKeyId"`
	SkeletonId     *chord.SkeletonId  `json:"skeletonId"`
	FormulaId      string             `json:"formulaId"`
	Transform      []data.TransformKV `json:"transform"`
	BassPianoKeyId *int               `json:"bassPianoKeyId"`
}

// FormatDegreeOptions — FormatChordDegree 级数格式化选项（spec/06 §9.3）。
type FormatDegreeOptions struct {
	System       DegreeNotationSystem // 默认 SystemRoman
	Style        ChordSymbolStyle     // 默认 StyleScore
	QualityStyle ChordQualityStyle    // 默认 QualityStandard
	IncludeBass  *bool                // 默认 true
}

var (
	formatLetters    = [7]string{"C", "D", "E", "F", "G", "A", "B"}
	formatStepIdx    = map[string]int{"C": 0, "D": 1, "E": 2, "F": 3, "G": 4, "A": 5, "B": 6}
	formatStepSemi   = map[string]int{"C": 0, "D": 2, "E": 4, "F": 5, "G": 7, "A": 9, "B": 11}
	asciiReplacer    = strings.NewReplacer("°7", "dim7", "°", "dim", "ø", "m7b5", "♯", "#", "♭", "b")
	fixedSpellTables = map[AccidentalPreference][12]string{
		PreferMixed:          {"C", "C♯", "D", "E♭", "E", "F", "F♯", "G", "A♭", "A", "B♭", "B"},
		PreferSharp:          {"C", "C♯", "D", "D♯", "E", "F", "F♯", "G", "G♯", "A", "A♯", "B"},
		PreferFlat:           {"C", "D♭", "D", "E♭", "E", "F", "G♭", "G", "A♭", "A", "B♭", "B"},
		PreferPianoKeySymbol: {"C", "P", "D", "Q", "E", "F", "X", "G", "Y", "A", "Z", "B"},
	}
)

type resolvedChordTarget struct {
	kind             string // "chord" | "power5" | "special_set" | "no_chord" | "unknown"
	rootPianoKeyId   int
	bassPianoKeyId   *int
	skeletonId       *chord.SkeletonId
	decorations      chord.TransformPanel
	matchedMeta      *data.ChordFormulaData
	formulaId        string
	rawQualitySymbol string
	cnName           string
	transform        []data.TransformKV
}

func assertValidPianoKeyId(pk int, label string) error {
	if pk < 0 || pk > 11 {
		return fmt.Errorf("%s must be an integer between 0 and 11.", label)
	}
	return nil
}

func validateKeyContext(kc *KeyContext) error {
	if err := assertValidPianoKeyId(kc.TonicPianoKeyId, "keyContext.tonicPianoKeyId"); err != nil {
		return err
	}
	if kc.Mode != "major" && kc.Mode != "minor" {
		return fmt.Errorf("Invalid keyContext.mode: %q.", kc.Mode)
	}
	if kc.StaveAlters != nil {
		if *kc.StaveAlters < -7 || *kc.StaveAlters > 7 {
			return fmt.Errorf("keyContext.staveAlters must be an integer between -7 and 7.")
		}
	}
	return nil
}

func formatStepAlter(step string, alter int) string {
	if alter == 0 {
		return step
	}
	if alter > 0 {
		return step + strings.Repeat("♯", alter)
	}
	return step + strings.Repeat("♭", -alter)
}

func toAsciiStyle(text string) string {
	return asciiReplacer.Replace(text)
}

func applyQualityStyleToMajorPrefix(quality string, qualityStyle ChordQualityStyle, style ChordSymbolStyle) string {
	effectiveQuality := qualityStyle
	if qualityStyle == QualityJazz && style == StyleAscii {
		effectiveQuality = QualityShort
	}
	if effectiveQuality == QualityStandard {
		return quality
	}
	if strings.HasPrefix(quality, "maj") {
		rest := quality[3:]
		if strings.HasPrefix(rest, "7") || strings.HasPrefix(rest, "9") || strings.HasPrefix(rest, "11") || strings.HasPrefix(rest, "13") {
			prefix := "M"
			if effectiveQuality == QualityJazz {
				prefix = "Δ"
			}
			return prefix + rest
		}
	}
	return quality
}

type resolvedKeySig struct {
	staveAlters int
	tonicStep   string
	tonicAlter  int
	hasTonic    bool
}

func prefersFlatOnEnharmonicTie(tonicPianoKeyId int, prefer AccidentalPreference) bool {
	if prefer == PreferFlat {
		return true
	}
	if prefer == PreferSharp {
		return false
	}
	return strings.Contains(fixedSpellTables[PreferMixed][tonicPianoKeyId], "♭")
}

func intAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func resolvePracticalKeySignature(kc *KeyContext, prefer AccidentalPreference) resolvedKeySig {
	var candidates []data.FifthData
	for _, entry := range data.Fifth {
		if entry.Mode != kc.Mode {
			continue
		}
		if entry.CircleId < 0 || entry.CircleId > 12 {
			continue
		}
		if intAbs(entry.RawStaveAlters) > 7 {
			continue
		}
		pk := ((formatStepSemi[entry.RawNoteStep]+entry.RawNoteAlter)%12 + 12) % 12
		if pk == kc.TonicPianoKeyId {
			candidates = append(candidates, entry)
		}
	}

	if kc.StaveAlters != nil {
		for _, c := range candidates {
			if c.RawStaveAlters == *kc.StaveAlters {
				return resolvedKeySig{
					staveAlters: c.RawStaveAlters,
					tonicStep:   c.RawNoteStep,
					tonicAlter:  c.RawNoteAlter,
					hasTonic:    true,
				}
			}
		}
	}

	if len(candidates) == 0 {
		alters := 0
		if kc.StaveAlters != nil {
			alters = *kc.StaveAlters
		}
		return resolvedKeySig{staveAlters: alters}
	}

	preferFlat := prefersFlatOnEnharmonicTie(kc.TonicPianoKeyId, prefer)
	sort.SliceStable(candidates, func(i, j int) bool {
		absDiff := intAbs(candidates[i].RawStaveAlters) - intAbs(candidates[j].RawStaveAlters)
		if absDiff != 0 {
			return absDiff < 0
		}
		if preferFlat {
			return candidates[i].RawStaveAlters < candidates[j].RawStaveAlters
		}
		return candidates[i].RawStaveAlters > candidates[j].RawStaveAlters
	})
	best := candidates[0]
	staveAlters := best.RawStaveAlters
	if kc.StaveAlters != nil {
		staveAlters = *kc.StaveAlters
	}
	return resolvedKeySig{
		staveAlters: staveAlters,
		tonicStep:   best.RawNoteStep,
		tonicAlter:  best.RawNoteAlter,
		hasTonic:    true,
	}
}

func spellPianoKeyId(pianoKeyId int, prefer AccidentalPreference, style ChordSymbolStyle, kc *KeyContext) string {
	rawSpelling := ""
	if kc != nil {
		resolvedKey := resolvePracticalKeySignature(kc, prefer)
		modeId := "NATURAL_MAJOR"
		if kc.Mode == "minor" {
			modeId = "NATURAL_MINOR"
		}
		modeMeta, _ := scalemode.MetaById(modeId)
		if resolvedKey.hasTonic && modeMeta != nil {
			tonicIdx := formatStepIdx[resolvedKey.tonicStep]
			for d := 1; d <= 7; d++ {
				semi := modeMeta.DegreeSemitones[d-1]
				if semi < 0 {
					continue
				}
				if (kc.TonicPianoKeyId+semi)%12 == pianoKeyId {
					step := formatLetters[(tonicIdx+d-1)%7]
					naturalDist := (formatStepSemi[step] - formatStepSemi[resolvedKey.tonicStep] + 12) % 12
					alter := resolvedKey.tonicAlter + semi - naturalDist
					rawSpelling = formatStepAlter(step, alter)
					break
				}
			}
		}
		if rawSpelling == "" {
			if resolvedKey.staveAlters > 0 {
				rawSpelling = fixedSpellTables[PreferSharp][pianoKeyId]
			} else if resolvedKey.staveAlters < 0 {
				rawSpelling = fixedSpellTables[PreferFlat][pianoKeyId]
			} else {
				rawSpelling = fixedSpellTables[prefer][pianoKeyId]
			}
		}
	} else {
		rawSpelling = fixedSpellTables[prefer][pianoKeyId]
	}

	if style == StyleAscii {
		return toAsciiStyle(rawSpelling)
	}
	return rawSpelling
}

func cloneDecorationsFromMeta(meta *data.ChordFormulaData) chord.TransformPanel {
	panel := chord.TransformPanel{}
	for k, v := range meta.Decorations {
		if v != "" {
			panel[k] = v
		}
	}
	return panel
}

func copyTransformKVs(in []data.TransformKV) []data.TransformKV {
	if len(in) == 0 {
		return nil
	}
	out := make([]data.TransformKV, len(in))
	for i, kv := range in {
		vals := make([]int, len(kv.Value))
		copy(vals, kv.Value)
		out[i] = data.TransformKV{Key: kv.Key, Value: vals}
	}
	return out
}

func resolveFromChord(c *chord.Chord) (resolvedChordTarget, error) {
	if c == nil {
		return resolvedChordTarget{}, fmt.Errorf("nil Chord target")
	}
	sk := c.SkeletonId()
	dec := c.Decorations()
	matchedMeta := chordformula.MatchFormulaBySkeleton(sk, dec)
	fid := string(sk)
	if matchedMeta != nil {
		fid = matchedMeta.Id
	}
	return resolvedChordTarget{
		kind:             "chord",
		rootPianoKeyId:   c.RootPianoKeyId,
		skeletonId:       &sk,
		decorations:      dec,
		matchedMeta:      matchedMeta,
		formulaId:        fid,
		rawQualitySymbol: c.ScoreSymbol(),
		cnName:           c.CnName(),
	}, nil
}

func resolveFromParsed(p chord.ParsedChordSymbol) (resolvedChordTarget, error) {
	if p.Kind == chord.KindNoChord || p.Kind == chord.KindUnknown {
		return resolvedChordTarget{kind: string(p.Kind)}, nil
	}
	if p.Kind == chord.KindPower {
		if p.RootPianoKeyId == nil {
			return resolvedChordTarget{}, fmt.Errorf("power chord missing rootPianoKeyId")
		}
		if err := assertValidPianoKeyId(*p.RootPianoKeyId, "rootPianoKeyId"); err != nil {
			return resolvedChordTarget{}, err
		}
		if p.BassPianoKeyId != nil {
			if err := assertValidPianoKeyId(*p.BassPianoKeyId, "bassPianoKeyId"); err != nil {
				return resolvedChordTarget{}, err
			}
		}
		return resolvedChordTarget{
			kind:             "power5",
			rootPianoKeyId:   *p.RootPianoKeyId,
			bassPianoKeyId:   p.BassPianoKeyId,
			formulaId:        "power5",
			rawQualitySymbol: "5",
			cnName:           "五度和弦",
		}, nil
	}
	if p.RootPianoKeyId == nil {
		return resolvedChordTarget{}, fmt.Errorf("chord missing rootPianoKeyId")
	}
	if err := assertValidPianoKeyId(*p.RootPianoKeyId, "rootPianoKeyId"); err != nil {
		return resolvedChordTarget{}, err
	}
	if p.BassPianoKeyId != nil {
		if err := assertValidPianoKeyId(*p.BassPianoKeyId, "bassPianoKeyId"); err != nil {
			return resolvedChordTarget{}, err
		}
	}
	if p.SkeletonId == nil || !chord.IsSkeletonId(string(*p.SkeletonId)) {
		return resolvedChordTarget{}, fmt.Errorf("Invalid skeletonId: %v.", p.SkeletonId)
	}
	sk := *p.SkeletonId
	dec := chord.TransformPanel{}
	for k, v := range p.Decorations {
		if v != "" {
			dec[k] = v
		}
	}
	matchedMeta := chordformula.MatchFormulaBySkeleton(sk, dec)
	skelMeta := chordformula.LookupById(string(sk))
	baseDisplay := ""
	skelCn := string(sk)
	if skelMeta != nil {
		baseDisplay = skelMeta.ScoreDisplay
		skelCn = skelMeta.CnName
	}
	rawQuality := chord.GetScoreSymbol(baseDisplay, dec)
	fid := string(sk)
	cnName := skelCn + chord.GetScoreSymbol("", dec)
	if matchedMeta != nil {
		rawQuality = matchedMeta.ScoreDisplay
		fid = matchedMeta.Id
		cnName = matchedMeta.CnName
	}
	return resolvedChordTarget{
		kind:             "chord",
		rootPianoKeyId:   *p.RootPianoKeyId,
		bassPianoKeyId:   p.BassPianoKeyId,
		skeletonId:       &sk,
		decorations:      dec,
		matchedMeta:      matchedMeta,
		formulaId:        fid,
		rawQualitySymbol: rawQuality,
		cnName:           cnName,
	}, nil
}

func resolveFromFormatInput(in FormatChordInput) (resolvedChordTarget, error) {
	if err := assertValidPianoKeyId(in.RootPianoKeyId, "rootPianoKeyId"); err != nil {
		return resolvedChordTarget{}, err
	}

	var resolvedBass *int
	if in.BassPianoKeyId != nil {
		if err := assertValidPianoKeyId(*in.BassPianoKeyId, "bassPianoKeyId"); err != nil {
			return resolvedChordTarget{}, err
		}
		v := *in.BassPianoKeyId
		resolvedBass = &v
	} else if len(in.MidiPitchList) > 0 {
		b, err := GetBassPianoKeyId(in.MidiPitchList)
		if err != nil {
			return resolvedChordTarget{}, err
		}
		resolvedBass = &b
	}

	transform := copyTransformKVs(in.Transform)

	if in.IsChordFormula != nil && !*in.IsChordFormula {
		cn := in.CnName
		if cn == "" {
			cn = in.FormulaId
		}
		return resolvedChordTarget{
			kind:           "special_set",
			rootPianoKeyId: in.RootPianoKeyId,
			bassPianoKeyId: resolvedBass,
			formulaId:      in.FormulaId,
			cnName:         cn,
			transform:      transform,
		}, nil
	}

	if in.FormulaId == "power5" {
		cn := in.CnName
		if cn == "" {
			cn = "五度和弦"
		}
		return resolvedChordTarget{
			kind:             "power5",
			rootPianoKeyId:   in.RootPianoKeyId,
			bassPianoKeyId:   resolvedBass,
			formulaId:        "power5",
			rawQualitySymbol: "5",
			cnName:           cn,
			transform:        transform,
		}, nil
	}

	// 当入参同时携带 SkeletonId 与 FormulaId 且未传 Decorations（如 ChromaChordCandidate /
	// NotesInChordResult / SimplifiedChord），优先走 FormulaId 以保留完整装饰性质
	if in.SkeletonId != nil && (in.Decorations != nil || in.FormulaId == "") {
		sk := *in.SkeletonId
		if !chord.IsSkeletonId(string(sk)) {
			return resolvedChordTarget{}, fmt.Errorf("Invalid skeletonId: %q.", string(sk))
		}
		dec := chord.TransformPanel{}
		for k, v := range in.Decorations {
			if v != "" {
				dec[k] = v
			}
		}
		matchedMeta := chordformula.MatchFormulaBySkeleton(sk, dec)
		skelMeta := chordformula.LookupById(string(sk))
		baseDisplay := ""
		skelCn := string(sk)
		if skelMeta != nil {
			baseDisplay = skelMeta.ScoreDisplay
			skelCn = skelMeta.CnName
		}
		rawQuality := chord.GetScoreSymbol(baseDisplay, dec)
		fid := string(sk)
		cnName := skelCn + chord.GetScoreSymbol("", dec)
		if matchedMeta != nil {
			rawQuality = matchedMeta.ScoreDisplay
			fid = matchedMeta.Id
			cnName = matchedMeta.CnName
		}
		return resolvedChordTarget{
			kind:             "chord",
			rootPianoKeyId:   in.RootPianoKeyId,
			bassPianoKeyId:   resolvedBass,
			skeletonId:       &sk,
			decorations:      dec,
			matchedMeta:      matchedMeta,
			formulaId:        fid,
			rawQualitySymbol: rawQuality,
			cnName:           cnName,
			transform:        transform,
		}, nil
	}

	fid := in.FormulaId
	if fid == "" {
		fid = "maj3"
	}
	meta := chordformula.LookupById(fid)
	if meta == nil {
		return resolvedChordTarget{}, fmt.Errorf("Unknown chord formulaId: %q.", fid)
	}
	sk := chord.SkeletonId(meta.SkeletonId)
	return resolvedChordTarget{
		kind:             "chord",
		rootPianoKeyId:   in.RootPianoKeyId,
		bassPianoKeyId:   resolvedBass,
		skeletonId:       &sk,
		decorations:      cloneDecorationsFromMeta(meta),
		matchedMeta:      meta,
		formulaId:        meta.Id,
		rawQualitySymbol: meta.ScoreDisplay,
		cnName:           meta.CnName,
		transform:        transform,
	}, nil
}

func resolveChordFormattingTarget(input ChordDisplayTarget) (resolvedChordTarget, error) {
	switch v := input.(type) {
	case *chord.Chord:
		return resolveFromChord(v)
	case chord.Chord:
		return resolveFromChord(&v)
	case chord.ParsedChordSymbol:
		return resolveFromParsed(v)
	case *chord.ParsedChordSymbol:
		if v == nil {
			return resolvedChordTarget{}, fmt.Errorf("nil ParsedChordSymbol target")
		}
		return resolveFromParsed(*v)
	case FormatChordInput:
		return resolveFromFormatInput(v)
	case *FormatChordInput:
		if v == nil {
			return resolvedChordTarget{}, fmt.Errorf("nil FormatChordInput target")
		}
		return resolveFromFormatInput(*v)
	case ChordFindResult:
		isCF := v.IsChordFormula
		bass := v.BassPianoKeyId
		return resolveFromFormatInput(FormatChordInput{
			RootPianoKeyId: v.RootPianoKeyId,
			FormulaId:      v.FormulaId,
			IsChordFormula: &isCF,
			CnName:         v.CnName,
			Transform:      v.Transform,
			BassPianoKeyId: &bass,
		})
	case *ChordFindResult:
		if v == nil {
			return resolvedChordTarget{}, fmt.Errorf("nil ChordFindResult target")
		}
		return resolveChordFormattingTarget(*v)
	case FindResult:
		if v.Type != "chord" {
			return resolvedChordTarget{}, fmt.Errorf("FindResult of type %q cannot be formatted as chord.", v.Type)
		}
		return resolveChordFormattingTarget(v.ChordFindResult)
	case *FindResult:
		if v == nil {
			return resolvedChordTarget{}, fmt.Errorf("nil FindResult target")
		}
		return resolveChordFormattingTarget(*v)
	case HashResult:
		isCF := v.IsChordFormula
		return resolveFromFormatInput(FormatChordInput{
			RootPianoKeyId: v.RootPianoKeyId,
			FormulaId:      v.FormulaId,
			IsChordFormula: &isCF,
			CnName:         v.CnName,
			Transform:      v.Transform,
		})
	case *HashResult:
		if v == nil {
			return resolvedChordTarget{}, fmt.Errorf("nil HashResult target")
		}
		return resolveChordFormattingTarget(*v)
	case NotesInChordResult:
		return resolveFromFormatInput(FormatChordInput{
			RootPianoKeyId: v.RootPianoKeyId,
			SkeletonId:     v.SkeletonId,
			FormulaId:      v.FormulaId,
		})
	case *NotesInChordResult:
		if v == nil {
			return resolvedChordTarget{}, fmt.Errorf("nil NotesInChordResult target")
		}
		return resolveChordFormattingTarget(*v)
	case ChromaChordCandidate:
		return resolveFromFormatInput(FormatChordInput{
			RootPianoKeyId: v.RootPianoKeyId,
			SkeletonId:     v.SkeletonId,
			FormulaId:      v.FormulaId,
			BassPianoKeyId: v.BassPianoKeyId,
		})
	case *ChromaChordCandidate:
		if v == nil {
			return resolvedChordTarget{}, fmt.Errorf("nil ChromaChordCandidate target")
		}
		return resolveChordFormattingTarget(*v)
	case SimplifiedChord:
		return resolveFromFormatInput(FormatChordInput{
			RootPianoKeyId: v.RootPianoKeyId,
			SkeletonId:     v.SkeletonId,
			FormulaId:      v.FormulaId,
			Transform:      v.Transform,
			BassPianoKeyId: v.BassPianoKeyId,
		})
	case *SimplifiedChord:
		if v == nil {
			return resolvedChordTarget{}, fmt.Errorf("nil SimplifiedChord target")
		}
		return resolveChordFormattingTarget(*v)
	default:
		return resolvedChordTarget{}, fmt.Errorf("unsupported ChordDisplayTarget type: %T", input)
	}
}

// FormatChordSymbol — 调号与拼写偏好驱动的标准和弦记谱格式化（spec/06 §9.1，全链路零胶水直通）。
func FormatChordSymbol(input ChordDisplayTarget, options *FormatChordOptions) (string, error) {
	prefer := PreferMixed
	style := StyleScore
	qualityStyle := QualityStandard
	includeTransform := true
	includeBass := true
	var kc *KeyContext

	if options != nil {
		if options.Prefer != "" {
			prefer = options.Prefer
		}
		if options.Style != "" {
			style = options.Style
		}
		if options.QualityStyle != "" {
			qualityStyle = options.QualityStyle
		}
		if options.IncludeTransform != nil {
			includeTransform = *options.IncludeTransform
		}
		if options.IncludeBass != nil {
			includeBass = *options.IncludeBass
		}
		kc = options.KeyContext
	}

	if kc != nil {
		if err := validateKeyContext(kc); err != nil {
			return "", err
		}
	}

	target, err := resolveChordFormattingTarget(input)
	if err != nil {
		return "", err
	}
	if target.kind == "no_chord" {
		return "N.C.", nil
	}
	if target.kind == "unknown" {
		return "X", nil
	}

	rootStr := spellPianoKeyId(target.rootPianoKeyId, prefer, style, kc)

	var body string
	switch target.kind {
	case "special_set":
		body = rootStr + "·" + target.cnName
	case "power5":
		body = rootStr + "5"
	default:
		quality := applyQualityStyleToMajorPrefix(target.rawQualitySymbol, qualityStyle, style)
		if style == StyleAscii {
			quality = toAsciiStyle(quality)
		}
		body = rootStr + quality
	}

	if includeTransform && target.kind != "special_set" {
		tStr := RenderTransform(target.transform)
		if tStr != "" {
			if style == StyleAscii {
				tStr = toAsciiStyle(tStr)
			}
			body = body + "(" + tStr + ")"
		}
	}

	if includeBass && target.bassPianoKeyId != nil && *target.bassPianoKeyId != target.rootPianoKeyId {
		bassStr := spellPianoKeyId(*target.bassPianoKeyId, prefer, style, kc)
		body = body + "/" + bassStr
	}

	return body, nil
}

// ==================== SimplifyChord (Level 0–3, spec/06 §9.2) ====================

var (
	triadLevel1KeepDegrees  = []int{2, 4, 5, 6, 9, 11}
	tetradLevel1KeepDegrees = []int{5, 6}
)

func appendUniqueInt(slice []int, val int) []int {
	for _, x := range slice {
		if x == val {
			return slice
		}
	}
	return append(slice, val)
}

func mergeDecorationsAndTransform(decorations chord.TransformPanel, extra []data.TransformKV) []data.TransformKV {
	var omits, sharps, flats, adds []int
	for _, kv := range extra {
		switch kv.Key {
		case "omit":
			omits = append(omits, kv.Value...)
		case "sharp":
			sharps = append(sharps, kv.Value...)
		case "flat":
			flats = append(flats, kv.Value...)
		case "add":
			adds = append(adds, kv.Value...)
		}
	}
	for _, deg := range chord.ChordDegrees {
		val := decorations[deg]
		if val == "" {
			continue
		}
		if val == "omit" {
			omits = appendUniqueInt(omits, deg)
			continue
		}
		std := chord.DefaultChordDegreeInterval(deg)
		switch {
		case val == std:
			adds = appendUniqueInt(adds, deg)
		case val == "aug" || val == "aug+":
			sharps = appendUniqueInt(sharps, deg)
		case (std == "maj" && (val == "min" || val == "dim")) || (std == "p" && (val == "dim" || val == "dim-")):
			flats = appendUniqueInt(flats, deg)
		default:
			adds = appendUniqueInt(adds, deg)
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

// SimplifyChord — 和弦四档简化投影（Level 0–3，与 18 功能骨架 / 6 根基骨架严格对齐，spec/06 §9.2）。
func SimplifyChord(input ChordDisplayTarget, level int) (SimplifiedChord, error) {
	if level < 0 || level > 3 {
		return SimplifiedChord{}, fmt.Errorf("simplifyChord level must be 0, 1, 2, or 3 (got %d).", level)
	}
	target, err := resolveChordFormattingTarget(input)
	if err != nil {
		return SimplifiedChord{}, err
	}
	if target.kind == "no_chord" || target.kind == "unknown" {
		return SimplifiedChord{}, fmt.Errorf("Cannot simplify non-chord sentinel symbol.")
	}
	if target.kind == "special_set" {
		return SimplifiedChord{
			RootPianoKeyId: target.rootPianoKeyId,
			SkeletonId:     nil,
			FormulaId:      target.formulaId,
			Transform:      copyTransformKVs(target.transform),
			BassPianoKeyId: target.bassPianoKeyId,
		}, nil
	}
	if target.kind == "power5" {
		var tr []data.TransformKV
		var bass *int
		if level == 0 {
			tr = copyTransformKVs(target.transform)
			bass = target.bassPianoKeyId
		}
		return SimplifiedChord{
			RootPianoKeyId: target.rootPianoKeyId,
			SkeletonId:     nil,
			FormulaId:      "power5",
			Transform:      tr,
			BassPianoKeyId: bass,
		}, nil
	}

	sk := *target.skeletonId
	skPtr := func(id chord.SkeletonId) *chord.SkeletonId {
		v := id
		return &v
	}

	switch level {
	case 0:
		if target.matchedMeta != nil {
			return SimplifiedChord{
				RootPianoKeyId: target.rootPianoKeyId,
				SkeletonId:     skPtr(sk),
				FormulaId:      target.matchedMeta.Id,
				Transform:      copyTransformKVs(target.transform),
				BassPianoKeyId: target.bassPianoKeyId,
			}, nil
		}
		return SimplifiedChord{
			RootPianoKeyId: target.rootPianoKeyId,
			SkeletonId:     skPtr(sk),
			FormulaId:      string(sk),
			Transform:      mergeDecorationsAndTransform(target.decorations, target.transform),
			BassPianoKeyId: target.bassPianoKeyId,
		}, nil

	case 1:
		keepList := tetradLevel1KeepDegrees
		if chord.IsTriadSkeletonId(string(sk)) {
			keepList = triadLevel1KeepDegrees
		}
		kept := chord.TransformPanel{}
		for _, deg := range keepList {
			if val := target.decorations[deg]; val != "" && val != "omit" {
				kept[deg] = val
			}
		}
		fid := string(sk)
		if matched := chordformula.MatchFormulaBySkeleton(sk, kept); matched != nil {
			fid = matched.Id
		}
		return SimplifiedChord{
			RootPianoKeyId: target.rootPianoKeyId,
			SkeletonId:     skPtr(sk),
			FormulaId:      fid,
		}, nil

	case 2:
		return SimplifiedChord{
			RootPianoKeyId: target.rootPianoKeyId,
			SkeletonId:     skPtr(sk),
			FormulaId:      string(sk),
		}, nil

	default: // level == 3
		triadSk := chord.SkeletonId(chordformula.SkeletonToTriad(sk))
		return SimplifiedChord{
			RootPianoKeyId: target.rootPianoKeyId,
			SkeletonId:     skPtr(triadSk),
			FormulaId:      string(triadSk),
		}, nil
	}
}

// ==================== FormatChordDegree (Roman / Nashville, spec/06 §9.3) ====================

type degreePair struct {
	roman     string
	nashville string
}

var (
	majorDegreeTable = [12]degreePair{
		0:  {"I", "1"},
		1:  {"♭II", "b2"},
		2:  {"II", "2"},
		3:  {"♭III", "b3"},
		4:  {"III", "3"},
		5:  {"IV", "4"},
		7:  {"V", "5"},
		8:  {"♭VI", "b6"},
		9:  {"VI", "6"},
		10: {"♭VII", "b7"},
		11: {"VII", "7"},
	}
	minorDegreeTable = [12]degreePair{
		0:  {"I", "1"},
		1:  {"♭II", "b2"},
		2:  {"II", "2"},
		3:  {"III", "3"},
		4:  {"♯III", "#3"},
		5:  {"IV", "4"},
		7:  {"V", "5"},
		8:  {"VI", "6"},
		9:  {"♯VI", "#6"},
		10: {"VII", "7"},
		11: {"♯VII", "#7"},
	}
	tritoneSharpFour = degreePair{"♯IV", "#4"}
	tritoneFlatFive  = degreePair{"♭V", "b5"}
)

func lookupRelativeDegree(delta int, mode string, isMinorFamily bool) degreePair {
	if delta == 6 {
		if isMinorFamily {
			return tritoneSharpFour
		}
		return tritoneFlatFive
	}
	if mode == "major" {
		return majorDegreeTable[delta]
	}
	return minorDegreeTable[delta]
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

// FormatChordDegree — 罗马数字 / Nashville 相对级数格式化（spec/06 §9.3，全链路零胶水直通）。
func FormatChordDegree(input ChordDisplayTarget, keyContext KeyContext, options *FormatDegreeOptions) (string, error) {
	if err := validateKeyContext(&keyContext); err != nil {
		return "", err
	}

	system := SystemRoman
	style := StyleScore
	qualityStyle := QualityStandard
	includeBass := true

	if options != nil {
		if options.System != "" {
			system = options.System
		}
		if options.Style != "" {
			style = options.Style
		}
		if options.QualityStyle != "" {
			qualityStyle = options.QualityStyle
		}
		if options.IncludeBass != nil {
			includeBass = *options.IncludeBass
		}
	}

	if system != SystemRoman && system != SystemNashville {
		return "", fmt.Errorf("Invalid degree notation system: %q.", string(system))
	}

	target, err := resolveChordFormattingTarget(input)
	if err != nil {
		return "", err
	}
	if target.kind == "no_chord" {
		return "N.C.", nil
	}
	if target.kind == "unknown" {
		return "X", nil
	}

	isMinorFamily := false
	if target.kind == "chord" && target.skeletonId != nil {
		if target.matchedMeta != nil {
			tags := target.matchedMeta.Tags
			isMinorFamily = containsString(tags, "min") || containsString(tags, "dim") || containsString(tags, "halfdim")
		} else {
			triad := chordformula.SkeletonToTriad(*target.skeletonId)
			isMinorFamily = triad == chord.TriadMin3 || triad == chord.TriadDim3
		}
	}

	delta := ((target.rootPianoKeyId-keyContext.TonicPianoKeyId)%12 + 12) % 12
	degPair := lookupRelativeDegree(delta, keyContext.Mode, isMinorFamily)

	var body string
	if system == SystemRoman {
		romanPrefix := degPair.roman
		if isMinorFamily {
			romanPrefix = strings.ToLower(romanPrefix)
		}
		if style == StyleAscii {
			romanPrefix = toAsciiStyle(romanPrefix)
		}

		switch target.kind {
		case "special_set":
			body = romanPrefix + "·" + target.cnName
		case "power5":
			body = romanPrefix + "5"
		default:
			suffix := target.rawQualitySymbol
			if style == StyleAscii {
				suffix = toAsciiStyle(suffix)
			}
			if isMinorFamily {
				if strings.HasPrefix(suffix, "m") && !strings.HasPrefix(suffix, "maj") {
					suffix = suffix[1:]
				}
				if strings.HasPrefix(suffix, "M") {
					rest := suffix[1:]
					if strings.HasPrefix(rest, "7") || strings.HasPrefix(rest, "9") || strings.HasPrefix(rest, "11") || strings.HasPrefix(rest, "13") {
						effectiveQuality := qualityStyle
						if qualityStyle == QualityJazz && style == StyleAscii {
							effectiveQuality = QualityShort
						}
						majToken := "M"
						switch effectiveQuality {
						case QualityStandard:
							majToken = "maj"
						case QualityJazz:
							majToken = "Δ"
						}
						suffix = majToken + rest
					}
				}
			} else {
				suffix = applyQualityStyleToMajorPrefix(suffix, qualityStyle, style)
			}
			body = romanPrefix + suffix
		}
	} else {
		nashvillePrefix := degPair.nashville
		switch target.kind {
		case "special_set":
			body = nashvillePrefix + "·" + target.cnName
		case "power5":
			body = nashvillePrefix + "5"
		default:
			suffix := applyQualityStyleToMajorPrefix(target.rawQualitySymbol, qualityStyle, style)
			if style == StyleAscii {
				suffix = toAsciiStyle(suffix)
			}
			body = nashvillePrefix + suffix
		}
	}

	if includeBass && target.bassPianoKeyId != nil && *target.bassPianoKeyId != target.rootPianoKeyId {
		bassDelta := ((*target.bassPianoKeyId-keyContext.TonicPianoKeyId)%12 + 12) % 12
		bassPair := lookupRelativeDegree(bassDelta, keyContext.Mode, isMinorFamily)
		body = body + "/" + bassPair.nashville
	}

	return body, nil
}
