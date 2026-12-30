package scale

import (
	"fmt"
	"sort"
	"strings"

	"github.com/guohub8080/music12/go/v6/data"
)

// StepAlter — 音名字母与变音值对（用于 Accidentals / EnharmonicRoot）。
type StepAlter struct {
	Step  string `json:"step"`
	Alter int    `json:"alter"`
}

// ScaleDegreeNote — 第三层音阶单度五线谱音名。
type ScaleDegreeNote struct {
	Degree     int    `json:"degree"`
	Step       string `json:"step"`
	Alter      int    `json:"alter"`
	PianoKeyId int    `json:"pianoKeyId"`
}

// ScaleSpelling — 第三层音阶五线谱音名拼写与变音统计（spec/05 §4.2）。
type ScaleSpelling struct {
	RootStep          string                   `json:"rootStep"`
	RootAlter         int                      `json:"rootAlter"`
	DegreeNotes       map[int]*ScaleDegreeNote `json:"degreeNotes"`
	Notes             []ScaleDegreeNote        `json:"notes"`
	NaturalNotesNum   int                      `json:"naturalNotesNum"`
	AlteredNotesNum   int                      `json:"alteredNotesNum"`
	SingleAlteredNum  int                      `json:"singleAlteredNum"`
	DoubleAlteredNum  int                      `json:"doubleAlteredNum"`
	AlterSum          int                      `json:"alterSum"`
	AlterDirectionSum int                      `json:"alterDirectionSum"`
	AbsAlterSum       int                      `json:"absAlterSum"`
	KeySignature      int                      `json:"keySignature"`
	Accidentals       []StepAlter              `json:"accidentals"`
	IsTheoretical     bool                     `json:"isTheoretical"`
	EnharmonicRoot    *StepAlter               `json:"enharmonicRoot"`
}

var (
	scaleLetters = [7]string{"C", "D", "E", "F", "G", "A", "B"}
	scaleStepIdx = map[string]int{"C": 0, "D": 1, "E": 2, "F": 3, "G": 4, "A": 5, "B": 6}
	semiOfStep   = map[string]int{"C": 0, "D": 2, "E": 4, "F": 5, "G": 7, "A": 9, "B": 11}
	fifthsPos    = map[string]int{"F": -1, "C": 0, "G": 1, "D": 2, "A": 3, "E": 4, "B": 5}
	sharpOrder   = [7]string{"F", "C", "G", "D", "A", "E", "B"}
	flatOrder    = [7]string{"B", "E", "A", "D", "G", "C", "F"}
	whiteKeys    = [12]bool{0: true, 2: true, 4: true, 5: true, 7: true, 9: true, 11: true}

	// 21 个 |rootAlter| <= 1 候选根音（17 常规根音 + 4 白键异名根音 B♯/C♭/E♯/F♭）
	scaleRootCandidates = [12][]StepAlter{
		0:  {{Step: "C", Alter: 0}, {Step: "B", Alter: 1}},
		1:  {{Step: "C", Alter: 1}, {Step: "D", Alter: -1}},
		2:  {{Step: "D", Alter: 0}},
		3:  {{Step: "D", Alter: 1}, {Step: "E", Alter: -1}},
		4:  {{Step: "E", Alter: 0}, {Step: "F", Alter: -1}},
		5:  {{Step: "F", Alter: 0}, {Step: "E", Alter: 1}},
		6:  {{Step: "F", Alter: 1}, {Step: "G", Alter: -1}},
		7:  {{Step: "G", Alter: 0}},
		8:  {{Step: "G", Alter: 1}, {Step: "A", Alter: -1}},
		9:  {{Step: "A", Alter: 0}},
		10: {{Step: "A", Alter: 1}, {Step: "B", Alter: -1}},
		11: {{Step: "B", Alter: 0}, {Step: "C", Alter: -1}},
	}
)

func intAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func isNormalScaleRoot(rootPianoKeyId int, rootAlter int) bool {
	return !(whiteKeys[rootPianoKeyId] && rootAlter != 0) && intAbs(rootAlter) <= 1
}

func formatStepAlterText(step string, alter int) string {
	if alter == 0 {
		return step
	}
	if alter > 0 {
		return step + strings.Repeat("♯", alter)
	}
	return step + strings.Repeat("♭", -alter)
}

func sigLetterAlters(sig int) map[string]int {
	m := map[string]int{}
	if sig > 0 {
		for i := 0; i < sig && i < 7; i++ {
			m[sharpOrder[i]] = 1
		}
	} else if sig < 0 {
		for i := 0; i < -sig && i < 7; i++ {
			m[flatOrder[i]] = -1
		}
	}
	return m
}

func deriveScaleSpellingCore(mode *data.ScaleModeData, rootPianoKeyId int, rootStep string, rootAlter int) (ScaleSpelling, bool) {
	rootStepIdx := scaleStepIdx[rootStep]
	degreeNotes := make(map[int]*ScaleDegreeNote, 7)
	notes := make([]ScaleDegreeNote, 0, mode.NotesNum)
	letterAlters := make([]StepAlter, 0, mode.NotesNum)

	var naturalNotesNum, alteredNotesNum, singleAlteredNum, doubleAlteredNum int
	var alterSum, alterDirectionSum, absAlterSum int

	for d := 1; d <= 7; d++ {
		semi := mode.DegreeSemitones[d-1]
		if semi < 0 {
			degreeNotes[d] = nil
			continue
		}
		step := scaleLetters[(rootStepIdx+d-1)%7]
		naturalDist := (semiOfStep[step] - semiOfStep[rootStep] + 12) % 12
		rawAlter := rootAlter + semi - naturalDist
		if intAbs(rawAlter) >= 3 {
			return ScaleSpelling{}, false
		}
		pk := (rootPianoKeyId + semi) % 12
		dn := ScaleDegreeNote{
			Degree:     d,
			Step:       step,
			Alter:      rawAlter,
			PianoKeyId: pk,
		}
		dnCopy := dn
		degreeNotes[d] = &dnCopy
		notes = append(notes, dn)
		letterAlters = append(letterAlters, StepAlter{Step: step, Alter: rawAlter})

		if rawAlter == 0 {
			naturalNotesNum++
		} else {
			alteredNotesNum++
			aa := intAbs(rawAlter)
			if aa == 1 {
				singleAlteredNum++
			} else if aa == 2 {
				doubleAlteredNum++
			}
			alterSum += rawAlter
			if rawAlter > 0 {
				alterDirectionSum++
			} else {
				alterDirectionSum--
			}
			absAlterSum += aa
		}
	}

	// 在 [-7, +7] 实用调号中找字母变音吻合度最高者（平手先取根音自身大调调号，再取偏离更少）
	parentSig := fifthsPos[rootStep] + 7*rootAlter
	bestSig := 0
	bestAgree := -1
	bestDev := 1 << 30
	bestIsParent := false

	for sig := -7; sig <= 7; sig++ {
		sigAlt := sigLetterAlters(sig)
		agree := 0
		dev := 0
		for _, la := range letterAlters {
			if sigAlt[la.Step] == la.Alter {
				agree++
			} else {
				dev++
			}
		}
		isParent := sig == parentSig
		if agree > bestAgree ||
			(agree == bestAgree && isParent && !bestIsParent) ||
			(agree == bestAgree && isParent == bestIsParent && dev < bestDev) {
			bestSig = sig
			bestAgree = agree
			bestDev = dev
			bestIsParent = isParent
		}
	}

	finalSigAlt := sigLetterAlters(bestSig)
	accidentals := []StepAlter{}
	for _, la := range letterAlters {
		if finalSigAlt[la.Step] != la.Alter {
			accidentals = append(accidentals, la)
		}
	}

	return ScaleSpelling{
		RootStep:          rootStep,
		RootAlter:         rootAlter,
		DegreeNotes:       degreeNotes,
		Notes:             notes,
		NaturalNotesNum:   naturalNotesNum,
		AlteredNotesNum:   alteredNotesNum,
		SingleAlteredNum:  singleAlteredNum,
		DoubleAlteredNum:  doubleAlteredNum,
		AlterSum:          alterSum,
		AlterDirectionSum: alterDirectionSum,
		AbsAlterSum:       absAlterSum,
		KeySignature:      bestSig,
		Accidentals:       accidentals,
		IsTheoretical:     doubleAlteredNum > 0 || naturalNotesNum == 0,
		EnharmonicRoot:    nil,
	}, true
}

func compareScaleSpellings(rootPianoKeyId int, a, b ScaleSpelling) int {
	aNorm, bNorm := 1, 1
	if isNormalScaleRoot(rootPianoKeyId, a.RootAlter) {
		aNorm = 0
	}
	if isNormalScaleRoot(rootPianoKeyId, b.RootAlter) {
		bNorm = 0
	}
	if aNorm != bNorm {
		return aNorm - bNorm
	}
	if a.DoubleAlteredNum != b.DoubleAlteredNum {
		return a.DoubleAlteredNum - b.DoubleAlteredNum
	}
	if a.AbsAlterSum != b.AbsAlterSum {
		return a.AbsAlterSum - b.AbsAlterSum
	}
	if a.AlteredNotesNum != b.AlteredNotesNum {
		return a.AlteredNotesNum - b.AlteredNotesNum
	}
	aFlat, bFlat := 1, 1
	if a.AlterSum < 0 {
		aFlat = 0
	}
	if b.AlterSum < 0 {
		bFlat = 0
	}
	if aFlat != bFlat {
		return aFlat - bFlat
	}
	return scaleStepIdx[a.RootStep] - scaleStepIdx[b.RootStep]
}

// GetSpellings — 枚举当前 RootPianoKeyId 下 21 个 |rootAlter| <= 1 候选根音拼写，
// 剔除 |alter| >= 3 方案，以 isNormal 为第 0 排序键按最简序排列并缓存（spec/05 §4.3）。
func (s *Scale) GetSpellings() []ScaleSpelling {
	if s.spellingsCached {
		out := make([]ScaleSpelling, len(s.spellingsCache))
		copy(out, s.spellingsCache)
		return out
	}
	candidates := scaleRootCandidates[s.rootPianoKeyId]
	valid := make([]ScaleSpelling, 0, len(candidates))
	for _, cand := range candidates {
		if sp, ok := deriveScaleSpellingCore(s.mode, s.rootPianoKeyId, cand.Step, cand.Alter); ok {
			valid = append(valid, sp)
		}
	}
	sort.SliceStable(valid, func(i, j int) bool {
		return compareScaleSpellings(s.rootPianoKeyId, valid[i], valid[j]) < 0
	})
	if len(valid) > 0 {
		preferred := valid[0]
		for i := range valid {
			sp := &valid[i]
			if sp.IsTheoretical &&
				(preferred.RootStep != sp.RootStep || preferred.RootAlter != sp.RootAlter) &&
				(!preferred.IsTheoretical || compareScaleSpellings(s.rootPianoKeyId, preferred, *sp) < 0) {
				sp.EnharmonicRoot = &StepAlter{Step: preferred.RootStep, Alter: preferred.RootAlter}
			}
		}
	}
	s.spellingsCache = valid
	s.spellingsCached = true
	out := make([]ScaleSpelling, len(valid))
	copy(out, valid)
	return out
}

// GetPreferredSpelling — 返回最实用的首选五线谱音阶拼写（同级打平时按 prefer="flat"|"sharp" 决胜，空串默认 "flat"）。
func (s *Scale) GetPreferredSpelling(prefer string) ScaleSpelling {
	spellings := s.GetSpellings()
	if len(spellings) == 0 {
		return ScaleSpelling{}
	}
	top := spellings[0]
	if prefer == "sharp" {
		topNorm := isNormalScaleRoot(s.rootPianoKeyId, top.RootAlter)
		for _, sp := range spellings {
			if isNormalScaleRoot(s.rootPianoKeyId, sp.RootAlter) == topNorm &&
				sp.DoubleAlteredNum == top.DoubleAlteredNum &&
				sp.AbsAlterSum == top.AbsAlterSum &&
				sp.AlteredNotesNum == top.AlteredNotesNum &&
				sp.AlterSum > 0 {
				return sp
			}
		}
	}
	return top
}

// GetSpelling — 按指定根音音名 (step, alter?) 获取第三层拼写（接受全部 35 个 |rootAlter| <= 2 根音）；
// alter == nil 时按 step 与 RootPianoKeyId 推导；键位不符或任一度触发 |alter| >= 3 时返回 error 并附同键合法等音建议。
func (s *Scale) GetSpelling(step string, alter *int) (ScaleSpelling, error) {
	stepBase, ok := semiOfStep[step]
	if !ok {
		return ScaleSpelling{}, fmt.Errorf("Invalid note step: %q.", step)
	}

	spellings := s.GetSpellings()
	var preferred *ScaleSpelling
	suggestText := ""
	if len(spellings) > 0 {
		preferred = &spellings[0]
		suggestText = formatStepAlterText(preferred.RootStep, preferred.RootAlter)
	}
	suggestSuffix := "."
	if suggestText != "" {
		suggestSuffix = fmt.Sprintf("; try enharmonic root %s.", suggestText)
	}

	var wantedAlter int
	if alter == nil {
		diff := ((s.rootPianoKeyId-stepBase)%12 + 12) % 12
		if diff > 6 {
			wantedAlter = diff - 12
		} else {
			wantedAlter = diff
		}
	} else {
		wantedAlter = *alter
	}

	if intAbs(wantedAlter) > 2 {
		return ScaleSpelling{}, fmt.Errorf(
			"Root spelling %s exceeds |alter| <= 2 for pianoKeyId=%d%s",
			formatStepAlterText(step, wantedAlter),
			s.rootPianoKeyId,
			suggestSuffix,
		)
	}

	derivedKeyId := ((stepBase+wantedAlter)%12 + 12) % 12
	if derivedKeyId != s.rootPianoKeyId {
		return ScaleSpelling{}, fmt.Errorf(
			"Root spelling %s (pianoKeyId=%d) does not match scale rootPianoKeyId=%d%s",
			formatStepAlterText(step, wantedAlter),
			derivedKeyId,
			s.rootPianoKeyId,
			suggestSuffix,
		)
	}

	for _, sp := range spellings {
		if sp.RootStep == step && sp.RootAlter == wantedAlter {
			return sp, nil
		}
	}

	derived, valid := deriveScaleSpellingCore(s.mode, s.rootPianoKeyId, step, wantedAlter)
	if !valid {
		return ScaleSpelling{}, fmt.Errorf(
			"Scale spelling %s %s does not exist in Layer 3 (requires |alter| >= 3)%s",
			formatStepAlterText(step, wantedAlter),
			s.mode.Id,
			suggestSuffix,
		)
	}

	if derived.IsTheoretical && preferred != nil &&
		(preferred.RootStep != derived.RootStep || preferred.RootAlter != derived.RootAlter) &&
		(!preferred.IsTheoretical || compareScaleSpellings(s.rootPianoKeyId, *preferred, derived) < 0) {
		derived.EnharmonicRoot = &StepAlter{Step: preferred.RootStep, Alter: preferred.RootAlter}
	}

	return derived, nil
}
