package interval

import (
	"errors"
	"fmt"

	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/note"
	"github.com/guohub8080/music12/go/v6/pianokey"
	"github.com/guohub8080/music12/go/v6/radix"
)

// GetIntervalBySemitoneGap — 按半音距离查自然音程（isNatural 表行，含三全音特例）。
// 负数取绝对值；无匹配返回空切片。例：6 → [aug4, dim5]（表内两行 isNatural 均为 true）。
func GetIntervalBySemitoneGap(semitoneGap int) ([]*Interval, error) {
	absGap := semitoneGap
	if absGap < 0 {
		absGap = -absGap
	}
	oct, within := absGap/12, absGap%12
	var res []*Interval
	for intervalIndex := range data.Intervals {
		row := &data.Intervals[intervalIndex]
		if row.IsNatural && row.SemitoneGap == within {
			iv, err := NewInterval(row.Type, row.Num+oct*7)
			if err != nil {
				return nil, err
			}
			res = append(res, iv)
		}
	}
	return res, nil
}

// IsPureInterval — 度数是否为纯音程家族（1/4/5 度及其八度扩展 8/11/12...）。
func IsPureInterval(degree int) (bool, error) {
	if degree <= 0 {
		return false, ErrIntervalNumber
	}
	withinDegree := (degree-1)%7 + 1
	return withinDegree == 1 || withinDegree == 4 || withinDegree == 5, nil
}

var (
	list145  = []string{"dim-", "dim", "p", "aug", "aug+"}
	list2367 = []string{"dim-", "dim", "min", "maj", "aug", "aug+"}
)

func slide(list []string, current string, move int) (string, error) {
	idx := -1
	for i, typeValue := range list {
		if typeValue == current {
			idx = i
			break
		}
	}
	if idx < 0 {
		return "", fmt.Errorf("%w: unknown interval type %q", ErrIntervalMismatch, current)
	}
	next := idx + move
	if next < 0 || next >= len(list) {
		return "", ErrIntervalBeyond
	}
	return list[next], nil
}

// IntervalSlide145 — 1/4/5 度音程类型滑动（正数向增，负数向减）。
func IntervalSlide145(current string, move int) (string, error) { return slide(list145, current, move) }

// IntervalSlide2367 — 2/3/6/7 度音程类型滑动。
func IntervalSlide2367(current string, move int) (string, error) {
	return slide(list2367, current, move)
}

var stepIDs = map[string]int{"C": 0, "D": 1, "E": 2, "F": 3, "G": 4, "A": 5, "B": 6}

// GetIntervalDegreeByStep — 仅按音名计算度数（1-7，不含前缀，升降与八度无关）。
func GetIntervalDegreeByStep(fromStep, toStep string, isAscending bool) (int, error) {
	from, ok1 := stepIDs[fromStep]
	to, ok2 := stepIDs[toStep]
	if !ok1 || !ok2 {
		return 0, fmt.Errorf("interval: invalid step name %q/%q", fromStep, toStep)
	}
	diff := to - from
	if !isAscending {
		diff = from - to
	}
	return (diff+7)%7 + 1, nil
}

// GetIntervalByComparingNotes — 比较两个音符求精确音程。
// 音高差（pitchValue）走十二进制拆位，音级差（octave×7+stepId）走七进制拆位；
// 两者八度位不一致时（等音跨界，如 B♯♯3→C4）对八度内半音做 ±12 修正。
func GetIntervalByComparingNotes(n1, n2 *note.Note) (*Interval, error) {
	semitoneGap := n2.PitchValue() - n1.PitchValue()
	b1 := n1.Octave*7 + n1.StepId()
	b2 := n2.Octave*7 + n2.StepId()

	// 半音距离为 0：同音高或等音（C4 vs B♯3 → 减二度）
	if semitoneGap == 0 {
		intervalGap := abs(b2-b1) + 1
		for intervalIndex := range data.Intervals {
			row := &data.Intervals[intervalIndex]
			if row.SemitoneGap == 0 && row.Num == intervalGap {
				return NewInterval(row.Type, row.Num)
			}
		}
		return nil, ErrParallelNoMatch
	}

	absGap := abs(semitoneGap)
	sgOct, sgWithin := absGap/12, absGap%12
	stepGap := abs(b2 - b1)
	stOct, stWithin := stepGap/7, stepGap%7

	// 等音八度边界修正
	if stOct != sgOct {
		sgWithin += 12 * (sgOct - stOct)
	}

	for intervalIndex := range data.Intervals {
		row := &data.Intervals[intervalIndex]
		if row.SemitoneGap == sgWithin && row.Num == stWithin+1 {
			return NewInterval(row.Type, stOct*7+stWithin+1)
		}
	}
	return nil, ErrNoInterval4Notes
}

// GetNoteByInterval — 按音程求目标音符（镜像 TS Note.getNoteByInterval / cls_getNoteByInterval）。
func GetNoteByInterval(n *note.Note, iv *Interval, isAscending bool) (*note.Note, error) {
	if iv == nil {
		return nil, errors.New("Interval is required.")
	}
	if n == nil {
		return nil, errors.New("Note is required.")
	}
	baseStepRadix, err := radix.StepRadixFromArrayStep(n.Octave, n.Step())
	if err != nil {
		return nil, err
	}
	delta := iv.Num - 1
	if !isAscending {
		delta = -delta
	}
	targetStepRadix := baseStepRadix.Add(delta)
	targetPitch := n.PitchValue() + iv.SemitoneGap
	if !isAscending {
		targetPitch = n.PitchValue() - iv.SemitoneGap
	}
	_, targetKeyId := pianokey.FromPitchInt(targetPitch)
	for i := range data.Notes {
		nd := &data.Notes[i]
		if nd.Step == targetStepRadix.Step() && nd.PianoKeyId == targetKeyId {
			return note.NewNote(nd.Step, nd.Alter, targetStepRadix.Octave())
		}
	}
	return nil, errors.New("No matching note found for the given interval.")
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
