package chord

import (
	"fmt"
	"sort"
	"strings"

	"github.com/guohub8080/music12/go/v6/interval"
	"github.com/guohub8080/music12/go/v6/note"
)

// StepAlter — 音名字母与变音值对（用于 EnharmonicRoot 等音建议）。
type StepAlter struct {
	Step  string `json:"step"`
	Alter int    `json:"alter"`
}

// ChordDegreeNote — 第三层和弦五线谱单音拼写（含七进制整除跨 C 界八度偏移）。
type ChordDegreeNote struct {
	Degree       int    `json:"degree"`
	Step         string `json:"step"`
	Alter        int    `json:"alter"`
	OctaveOffset int    `json:"octaveOffset"`
	PianoKeyId   int    `json:"pianoKeyId"`
}

// ChordSpelling — 第三层和弦五线谱音名拼写与变音统计（与 ScaleSpelling 镜像同构，spec/04 §4.2）。
type ChordSpelling struct {
	RootStep         string                  `json:"rootStep"`
	RootAlter        int                     `json:"rootAlter"`
	Notes            []ChordDegreeNote       `json:"notes"`
	DegreeNotes      map[int]ChordDegreeNote `json:"degreeNotes"`
	NaturalNotesNum  int                     `json:"naturalNotesNum"`
	AlteredNotesNum  int                     `json:"alteredNotesNum"`
	SingleAlteredNum int                     `json:"singleAlteredNum"`
	DoubleAlteredNum int                     `json:"doubleAlteredNum"`
	AlterSum         int                     `json:"alterSum"`
	AbsAlterSum      int                     `json:"absAlterSum"`
	IsTheoretical    bool                    `json:"isTheoretical"`
	EnharmonicRoot   *StepAlter              `json:"enharmonicRoot"`
}

var (
	spellingLetters = [7]string{"C", "D", "E", "F", "G", "A", "B"}
	stepIndexMap    = map[string]int{"C": 0, "D": 1, "E": 2, "F": 3, "G": 4, "A": 5, "B": 6}
	semiOfStep      = map[string]int{"C": 0, "D": 2, "E": 4, "F": 5, "G": 7, "A": 9, "B": 11}

	// 17 个标准 isNormal === true 候选根音（白键唯一自然根音，黑键一升一降）
	normalChordRoots = [12][]StepAlter{
		0:  {{Step: "C", Alter: 0}},
		1:  {{Step: "C", Alter: 1}, {Step: "D", Alter: -1}},
		2:  {{Step: "D", Alter: 0}},
		3:  {{Step: "D", Alter: 1}, {Step: "E", Alter: -1}},
		4:  {{Step: "E", Alter: 0}},
		5:  {{Step: "F", Alter: 0}},
		6:  {{Step: "F", Alter: 1}, {Step: "G", Alter: -1}},
		7:  {{Step: "G", Alter: 0}},
		8:  {{Step: "G", Alter: 1}, {Step: "A", Alter: -1}},
		9:  {{Step: "A", Alter: 0}},
		10: {{Step: "A", Alter: 1}, {Step: "B", Alter: -1}},
		11: {{Step: "B", Alter: 0}},
	}
)

func formatStepAlterText(step string, alter int) string {
	if alter == 0 {
		return step
	}
	if alter > 0 {
		return step + strings.Repeat("♯", alter)
	}
	return step + strings.Repeat("♭", -alter)
}

func intAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func deriveChordSpellingCore(
	rootPianoKeyId int,
	intervalList []IntervalEntry,
	rootStep string,
	rootAlter int,
) (ChordSpelling, bool) {
	rootStepIdx := stepIndexMap[rootStep]
	rootRaw := semiOfStep[rootStep] + rootAlter

	rootNote := ChordDegreeNote{
		Degree:       1,
		Step:         rootStep,
		Alter:        rootAlter,
		OctaveOffset: 0,
		PianoKeyId:   rootPianoKeyId,
	}

	notes := make([]ChordDegreeNote, 0, len(intervalList)+1)
	notes = append(notes, rootNote)
	degreeNotes := make(map[int]ChordDegreeNote, len(intervalList)+1)
	degreeNotes[1] = rootNote

	var naturalNotesNum, alteredNotesNum, singleAlteredNum, doubleAlteredNum, alterSum, absAlterSum int
	recordAlter := func(a int) {
		if a == 0 {
			naturalNotesNum++
			return
		}
		alteredNotesNum++
		aa := intAbs(a)
		if aa == 1 {
			singleAlteredNum++
		} else if aa == 2 {
			doubleAlteredNum++
		}
		alterSum += a
		absAlterSum += aa
	}

	recordAlter(rootAlter)

	for _, entry := range intervalList {
		iv, err := interval.NewInterval(entry.Type, entry.Degree)
		if err != nil {
			return ChordSpelling{}, false
		}
		// 纯整数七进制字母推进与跨 C 界八度进位
		stepSum := rootStepIdx + entry.Degree - 1
		step := spellingLetters[stepSum%7]
		octaveOffset := stepSum / 7
		targetRaw := rootRaw + iv.SemitoneGap
		rawAlter := targetRaw - octaveOffset*12 - semiOfStep[step]
		if intAbs(rawAlter) >= 3 {
			return ChordSpelling{}, false
		}
		pk := ((targetRaw % 12) + 12) % 12
		dn := ChordDegreeNote{
			Degree:       entry.Degree,
			Step:         step,
			Alter:        rawAlter,
			OctaveOffset: octaveOffset,
			PianoKeyId:   pk,
		}
		notes = append(notes, dn)
		degreeNotes[entry.Degree] = dn
		recordAlter(rawAlter)
	}

	return ChordSpelling{
		RootStep:         rootStep,
		RootAlter:        rootAlter,
		Notes:            notes,
		DegreeNotes:      degreeNotes,
		NaturalNotesNum:  naturalNotesNum,
		AlteredNotesNum:  alteredNotesNum,
		SingleAlteredNum: singleAlteredNum,
		DoubleAlteredNum: doubleAlteredNum,
		AlterSum:         alterSum,
		AbsAlterSum:      absAlterSum,
		IsTheoretical:    doubleAlteredNum > 0 || naturalNotesNum == 0,
		EnharmonicRoot:   nil,
	}, true
}

func compareChordSpellings(a, b ChordSpelling) int {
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
	return stepIndexMap[a.RootStep] - stepIndexMap[b.RootStep]
}

// GetSpellings — 枚举当前 RootPianoKeyId 下 17 个标准 IsNormal 候选根音拼写，
// 剔除 |alter| >= 3 方案并按确定性最简谱面序排列。
func (c *Chord) GetSpellings() []ChordSpelling {
	candidates := normalChordRoots[c.RootPianoKeyId]
	intervalList := c.IntervalList()
	valid := make([]ChordSpelling, 0, len(candidates))
	for _, cand := range candidates {
		if sp, ok := deriveChordSpellingCore(c.RootPianoKeyId, intervalList, cand.Step, cand.Alter); ok {
			valid = append(valid, sp)
		}
	}
	sort.SliceStable(valid, func(i, j int) bool {
		return compareChordSpellings(valid[i], valid[j]) < 0
	})
	if len(valid) > 0 {
		preferred := valid[0]
		for i := range valid {
			sp := &valid[i]
			if sp.IsTheoretical &&
				(preferred.RootStep != sp.RootStep || preferred.RootAlter != sp.RootAlter) &&
				(!preferred.IsTheoretical || compareChordSpellings(preferred, *sp) < 0) {
				sp.EnharmonicRoot = &StepAlter{Step: preferred.RootStep, Alter: preferred.RootAlter}
			}
		}
	}
	return valid
}

// GetPreferredSpelling — 返回最简首选五线谱和弦拼写（平手时按 prefer="flat"|"sharp" 决胜，空串默认 "flat"）。
func (c *Chord) GetPreferredSpelling(prefer string) ChordSpelling {
	spellings := c.GetSpellings()
	if len(spellings) == 0 {
		return ChordSpelling{}
	}
	top := spellings[0]
	if prefer == "sharp" {
		for _, s := range spellings {
			if s.DoubleAlteredNum == top.DoubleAlteredNum &&
				s.AbsAlterSum == top.AbsAlterSum &&
				s.AlteredNotesNum == top.AlteredNotesNum &&
				s.AlterSum > 0 {
				return s
			}
		}
	}
	return top
}

// GetSpelling — 指定根音音名 (step, alter?) 获取第三层拼写（接受全部 35 个 |rootAlter| <= 2 根音）；
// alter == nil 时按 step 与 RootPianoKeyId 推导；键位不符或任一度需 |alter| >= 3 时返回 error 并附同键合法等音建议。
func (c *Chord) GetSpelling(step string, alter *int) (ChordSpelling, error) {
	stepBase, ok := semiOfStep[step]
	if !ok {
		return ChordSpelling{}, fmt.Errorf("Invalid note step: %q.", step)
	}

	spellings := c.GetSpellings()
	var preferred *ChordSpelling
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
		diff := ((c.RootPianoKeyId-stepBase)%12 + 12) % 12
		if diff > 6 {
			wantedAlter = diff - 12
		} else {
			wantedAlter = diff
		}
	} else {
		wantedAlter = *alter
	}

	if intAbs(wantedAlter) > 2 {
		return ChordSpelling{}, fmt.Errorf(
			"Root spelling %s exceeds |alter| <= 2 for pianoKeyId=%d%s",
			formatStepAlterText(step, wantedAlter),
			c.RootPianoKeyId,
			suggestSuffix,
		)
	}

	derivedKeyId := ((stepBase+wantedAlter)%12 + 12) % 12
	if derivedKeyId != c.RootPianoKeyId {
		return ChordSpelling{}, fmt.Errorf(
			"Root spelling %s (pianoKeyId=%d) does not match chord rootPianoKeyId=%d%s",
			formatStepAlterText(step, wantedAlter),
			derivedKeyId,
			c.RootPianoKeyId,
			suggestSuffix,
		)
	}

	for _, s := range spellings {
		if s.RootStep == step && s.RootAlter == wantedAlter {
			return s, nil
		}
	}

	derived, valid := deriveChordSpellingCore(c.RootPianoKeyId, c.IntervalList(), step, wantedAlter)
	if !valid {
		return ChordSpelling{}, fmt.Errorf(
			"Chord spelling with root %s does not exist in Layer 3 (requires |alter| >= 3)%s",
			formatStepAlterText(step, wantedAlter),
			suggestSuffix,
		)
	}

	if derived.IsTheoretical && preferred != nil &&
		(preferred.RootStep != derived.RootStep || preferred.RootAlter != derived.RootAlter) &&
		(!preferred.IsTheoretical || compareChordSpellings(*preferred, derived) < 0) {
		derived.EnharmonicRoot = &StepAlter{Step: preferred.RootStep, Alter: preferred.RootAlter}
	}

	return derived, nil
}

// SpellingToNotes — 将第三层 ChordSpelling 按指定根音八度实例化为精确八度 []*note.Note（spec/04 §4.2）。
func SpellingToNotes(spelling ChordSpelling, rootOctave int) ([]*note.Note, error) {
	out := make([]*note.Note, 0, len(spelling.Notes))
	for _, n := range spelling.Notes {
		created, err := note.NewNote(n.Step, n.Alter, rootOctave+n.OctaveOffset)
		if err != nil {
			return nil, err
		}
		out = append(out, created)
	}
	return out, nil
}
