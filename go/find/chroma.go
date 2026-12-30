package find

import (
	"fmt"
	"math"
	"sort"

	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/chordformula"
	"github.com/guohub8080/music12/go/v6/data"
)

// ChromaPreset — Chroma 模板词表预设（spec/06 §10.3）。
type ChromaPreset string

const (
	PresetTriad      ChromaPreset = "triad"
	PresetPop14      ChromaPreset = "pop14"
	PresetSkeleton18 ChromaPreset = "skeleton18"
	PresetStandard51 ChromaPreset = "standard51"
	PresetAll97      ChromaPreset = "all97"
)

// ChromaScoreConfig — ScoreChroma / FindChordWeighted 配置项（spec/06 §10.1）。
// 指针字段为 nil 时采用规范默认值，显式传 0 或负值会如实校验。
type ChromaScoreConfig struct {
	BassChroma         []float64
	TopK               *int         // 默认 5
	Preset             ChromaPreset // 默认 PresetStandard51
	FormulaIds         []string     // 非 nil 时覆盖 Preset
	Tags               []string     // AND 语义标签过滤
	IncludePowerChord  *bool        // 默认 true
	ExtraTonePenalty   *float64     // α，默认 0.50
	MissingTonePenalty *float64     // β，默认 0.35
	RootBias           *float64     // γ_root，默认 0.15
	BassWeight         *float64     // γ_bass，默认 0.25
	ComplexityPenalty  *float64     // λ_comp，默认 0.04
}

// ChromaChordCandidate — Chroma 打分候选结果（spec/06 §10.1）。
type ChromaChordCandidate struct {
	RootPianoKeyId int               `json:"rootPianoKeyId"`
	SkeletonId     *chord.SkeletonId `json:"skeletonId"`
	FormulaId      string            `json:"formulaId"`
	Score          float64           `json:"score"`
	MatchedEnergy  float64           `json:"matchedEnergy"`
	ExtraEnergy    float64           `json:"extraEnergy"`
	Coverage       float64           `json:"coverage"`
	NotesNum       int               `json:"notesNum"`
	BassPianoKeyId *int              `json:"bassPianoKeyId"`
}

// WeightedMidiNote — 带权 MIDI 音符（Weight 为 nil 时默认 1.0）。
type WeightedMidiNote struct {
	Midi   int      `json:"midi"`
	Weight *float64 `json:"weight,omitempty"`
}

type chromaTemplate struct {
	formulaId  string
	skeletonId *chord.SkeletonId
	offsets    []int
	notesNum   int
	tags       []string
}

const chromaTieEpsilon = 1e-9

var (
	chromaPresetIds map[ChromaPreset][]string
	chromaTemplates map[string]chromaTemplate
)

func init() {
	triadIds := make([]string, len(chordformula.TriadSkeletonIds))
	for i, id := range chordformula.TriadSkeletonIds {
		triadIds[i] = string(id)
	}
	skeletonIds := make([]string, len(chordformula.SkeletonIds))
	for i, id := range chordformula.SkeletonIds {
		skeletonIds[i] = string(id)
	}
	pop14Ids := append(append([]string{}, triadIds...),
		"maj7", "dom7", "min7", "dim7", "halfdim7", "maj6", "min6", "maj3add9",
	)
	standard51Ids := append(append([]string{}, pop14Ids...),
		"minmaj7", "maj7#5", "maj3b5", "maj3add11", "min3add9", "min3add11",
		"maj6add9", "min6add9", "maj3add2", "min3add2", "maj3add#11", "min3add#11",
		"sus2add6", "sus4add6", "dom7sus2", "dom7sus4", "maj7sus2", "maj7sus4",
		"dom9sus4", "dom13sus4",
		"maj9", "dom9", "min9", "maj11", "dom11", "min11", "maj13", "dom13", "min13",
		"dom7#5", "dom7b5", "dom7b9", "dom7#9", "dom7#11", "dom7b13", "maj7#11", "min7b9",
	)
	all97Ids := make([]string, len(data.ChordFormulas))
	for i := range data.ChordFormulas {
		all97Ids[i] = data.ChordFormulas[i].Id
	}

	chromaPresetIds = map[ChromaPreset][]string{
		PresetTriad:      triadIds,
		PresetPop14:      pop14Ids,
		PresetSkeleton18: skeletonIds,
		PresetStandard51: standard51Ids,
		PresetAll97:      all97Ids,
	}

	chromaTemplates = make(map[string]chromaTemplate, len(data.ChordFormulas)+1)
	chromaTemplates["power5"] = chromaTemplate{
		formulaId:  "power5",
		skeletonId: nil,
		offsets:    []int{0, 7},
		notesNum:   2,
		tags:       nil,
	}
	for i := range data.ChordFormulas {
		meta := &data.ChordFormulas[i]
		seen := [12]bool{0: true}
		offsets := []int{0}
		for _, s := range meta.SemitonesList {
			pc := ((s % 12) + 12) % 12
			if !seen[pc] {
				seen[pc] = true
				offsets = append(offsets, pc)
			}
		}
		sk := chord.SkeletonId(meta.SkeletonId)
		chromaTemplates[meta.Id] = chromaTemplate{
			formulaId:  meta.Id,
			skeletonId: &sk,
			offsets:    offsets,
			notesNum:   len(offsets),
			tags:       meta.Tags,
		}
	}
}

func validateChromaVector(vec []float64, name string) (float64, error) {
	if len(vec) != 12 {
		return 0, fmt.Errorf("%s must have length 12.", name)
	}
	sum := 0.0
	for i := 0; i < 12; i++ {
		v := vec[i]
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return 0, fmt.Errorf("%s values must be finite and non-negative.", name)
		}
		sum += v
	}
	return sum, nil
}

func validateNonNegativeFinite(val float64, name string) error {
	if math.IsNaN(val) || math.IsInf(val, 0) || val < 0 {
		return fmt.Errorf("%s must be finite and non-negative.", name)
	}
	return nil
}

func resolveChromaTemplates(cfg *ChromaScoreConfig) ([]chromaTemplate, error) {
	includePower := true
	if cfg != nil && cfg.IncludePowerChord != nil {
		includePower = *cfg.IncludePowerChord
	}

	var selectedIds []string
	if cfg != nil && cfg.FormulaIds != nil {
		seen := map[string]bool{}
		for _, id := range cfg.FormulaIds {
			if _, ok := chromaTemplates[id]; !ok {
				return nil, fmt.Errorf("Unknown chord formulaId in scoreChroma: %q.", id)
			}
			if !includePower && id == "power5" {
				continue
			}
			if !seen[id] {
				seen[id] = true
				selectedIds = append(selectedIds, id)
			}
		}
	} else {
		preset := PresetStandard51
		if cfg != nil && cfg.Preset != "" {
			preset = cfg.Preset
		}
		list, ok := chromaPresetIds[preset]
		if !ok {
			return nil, fmt.Errorf("Unknown chroma preset: %q.", string(preset))
		}
		selectedIds = make([]string, 0, len(list)+1)
		selectedIds = append(selectedIds, list...)
		if includePower {
			selectedIds = append(selectedIds, "power5")
		}
	}

	templates := make([]chromaTemplate, 0, len(selectedIds))
	for _, id := range selectedIds {
		tpl := chromaTemplates[id]
		if cfg != nil && len(cfg.Tags) > 0 {
			ok := true
			for _, reqTag := range cfg.Tags {
				if !containsString(tpl.tags, reqTag) {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
		}
		templates = append(templates, tpl)
	}
	return templates, nil
}

// ScoreChroma — 12 维连续 Chroma 向量模板打分引擎（spec/06 §10.1–§10.3）。
func ScoreChroma(chroma []float64, cfg *ChromaScoreConfig) ([]ChromaChordCandidate, error) {
	chromaSum, err := validateChromaVector(chroma, "chroma")
	if err != nil {
		return nil, err
	}

	bassSum := 0.0
	if cfg != nil && cfg.BassChroma != nil {
		bassSum, err = validateChromaVector(cfg.BassChroma, "bassChroma")
		if err != nil {
			return nil, err
		}
	}

	topK := 5
	if cfg != nil && cfg.TopK != nil {
		topK = *cfg.TopK
	}
	if topK < 1 {
		return nil, fmt.Errorf("topK must be a positive integer.")
	}

	alpha := 0.50
	beta := 0.35
	gammaRoot := 0.15
	gammaBass := 0.25
	lambdaComp := 0.04
	if cfg != nil {
		if cfg.ExtraTonePenalty != nil {
			alpha = *cfg.ExtraTonePenalty
		}
		if cfg.MissingTonePenalty != nil {
			beta = *cfg.MissingTonePenalty
		}
		if cfg.RootBias != nil {
			gammaRoot = *cfg.RootBias
		}
		if cfg.BassWeight != nil {
			gammaBass = *cfg.BassWeight
		}
		if cfg.ComplexityPenalty != nil {
			lambdaComp = *cfg.ComplexityPenalty
		}
	}
	if err := validateNonNegativeFinite(alpha, "extraTonePenalty"); err != nil {
		return nil, err
	}
	if err := validateNonNegativeFinite(beta, "missingTonePenalty"); err != nil {
		return nil, err
	}
	if err := validateNonNegativeFinite(gammaRoot, "rootBias"); err != nil {
		return nil, err
	}
	if err := validateNonNegativeFinite(gammaBass, "bassWeight"); err != nil {
		return nil, err
	}
	if err := validateNonNegativeFinite(lambdaComp, "complexityPenalty"); err != nil {
		return nil, err
	}

	templates, err := resolveChromaTemplates(cfg)
	if err != nil {
		return nil, err
	}

	if chromaSum == 0 || len(templates) == 0 {
		return []ChromaChordCandidate{}, nil
	}

	var cNorm [12]float64
	for i := 0; i < 12; i++ {
		cNorm[i] = chroma[i] / chromaSum
	}

	var bNorm [12]float64
	var bassPianoKeyId *int
	if cfg != nil && cfg.BassChroma != nil && bassSum > 0 {
		bestIdx := 0
		bestVal := -1.0
		for i := 0; i < 12; i++ {
			val := cfg.BassChroma[i] / bassSum
			bNorm[i] = val
			if val > bestVal {
				bestVal = val
				bestIdx = i
			}
		}
		bassPianoKeyId = &bestIdx
	}

	candidates := make([]ChromaChordCandidate, 0, len(templates)*12)
	for _, tpl := range templates {
		n := tpl.notesNum
		tau := 1.0 / (4.0 * float64(n))
		extraTones := 0.0
		if n > 3 {
			extraTones = float64(n - 3)
		}

		for r := 0; r < 12; r++ {
			matchedEnergy := 0.0
			covAcc := 0.0
			for _, off := range tpl.offsets {
				pk := (r + off) % 12
				ck := cNorm[pk]
				matchedEnergy += ck
				ratio := ck / tau
				if ratio >= 1.0 {
					covAcc += 1.0
				} else {
					covAcc += ratio
				}
			}

			extraEnergy := 1.0 - matchedEnergy
			if extraEnergy < 0 {
				extraEnergy = 0
			}
			coverage := covAcc / float64(n)
			missRatio := 1.0 - coverage

			score := matchedEnergy -
				alpha*extraEnergy -
				beta*missRatio +
				gammaRoot*cNorm[r] +
				gammaBass*bNorm[r] -
				lambdaComp*extraTones

			var skCopy *chord.SkeletonId
			if tpl.skeletonId != nil {
				v := *tpl.skeletonId
				skCopy = &v
			}
			var bassCopy *int
			if bassPianoKeyId != nil {
				v := *bassPianoKeyId
				bassCopy = &v
			}

			candidates = append(candidates, ChromaChordCandidate{
				RootPianoKeyId: r,
				SkeletonId:     skCopy,
				FormulaId:      tpl.formulaId,
				Score:          score,
				MatchedEnergy:  matchedEnergy,
				ExtraEnergy:    extraEnergy,
				Coverage:       coverage,
				NotesNum:       n,
				BassPianoKeyId: bassCopy,
			})
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if math.Abs(a.Score-b.Score) > chromaTieEpsilon {
			return a.Score > b.Score
		}
		if math.Abs(a.MatchedEnergy-b.MatchedEnergy) > chromaTieEpsilon {
			return a.MatchedEnergy > b.MatchedEnergy
		}
		if a.NotesNum != b.NotesNum {
			return a.NotesNum < b.NotesNum
		}
		if a.RootPianoKeyId != b.RootPianoKeyId {
			return a.RootPianoKeyId < b.RootPianoKeyId
		}
		return a.FormulaId < b.FormulaId
	})

	if topK < len(candidates) {
		candidates = candidates[:topK]
	}
	return candidates, nil
}

// FindChordWeighted — 带权 MIDI 纵切窗口和弦识别（支持 2 音强力和弦与 8+ 音噪声窗口，spec/06 §10.4）。
func FindChordWeighted(notes []WeightedMidiNote, cfg *ChromaScoreConfig) ([]ChromaChordCandidate, error) {
	for _, item := range notes {
		w := 1.0
		if item.Weight != nil {
			w = *item.Weight
		}
		if math.IsNaN(w) || math.IsInf(w, 0) || w <= 0 {
			return nil, fmt.Errorf("Each weighted note weight must be a finite positive number.")
		}
	}

	if len(notes) == 0 {
		return []ChromaChordCandidate{}, nil
	}

	chroma := make([]float64, 12)
	minMidi := notes[0].Midi
	for _, item := range notes {
		w := 1.0
		if item.Weight != nil {
			w = *item.Weight
		}
		pk := ((item.Midi % 12) + 12) % 12
		chroma[pk] += w
		if item.Midi < minMidi {
			minMidi = item.Midi
		}
	}

	var effectiveCfg ChromaScoreConfig
	if cfg != nil {
		effectiveCfg = *cfg
	}
	if effectiveCfg.BassChroma == nil {
		autoBass := make([]float64, 12)
		for _, item := range notes {
			if item.Midi <= minMidi+2 {
				w := 1.0
				if item.Weight != nil {
					w = *item.Weight
				}
				pk := ((item.Midi % 12) + 12) % 12
				autoBass[pk] += w
			}
		}
		effectiveCfg.BassChroma = autoBass
	}

	return ScoreChroma(chroma, &effectiveCfg)
}
