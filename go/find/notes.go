// notes 家族——音符×调式查询，与 typescript/Find/notes/ 三件对齐。
// 输入域：pianoKeyId(0-11)（非 MIDI）。
package find

import (
	"github.com/guohub8080/music12/go/v5/data"
)

// NoteDegree — 音符在调式中的度数信息。
type NoteDegree struct {
	PianoKeyId int
	Degree     int
	Alter      int
}

// NotesInScale — 音符组在调式中的匹配信息。
type NotesInScale struct {
	NoteDegrees []NoteDegree
	Instance    *data.ScaleInstance
}

// NotesInScalesOptions — scaleModeIds 过滤。
type NotesInScalesOptions struct {
	ScaleModeIds []string
}

// NoteDegreeInScale — 单音在调式中的级数信息。
type NoteDegreeInScale struct {
	Degree   int
	Alter    int
	Instance *data.ScaleInstance
}

// DegreePositionConstraint — 度数位置约束（复音程 8-14 自动归一）。
type DegreePositionConstraint struct {
	PianoKeyId int
	As         int
}

// ScaleData — findScaleByDegreePositions 返回的调式数据。
type ScaleData struct {
	RootNotePianoKey         int
	ScaleModeId              string
	NotesPianoKeyList        []int
	OrderedNotesPianoKeyList []int
}

func modeIdOf(inst *data.ScaleInstance) string {
	return data.ScaleModes[inst.ModeIdx].Id
}

func modeAllowed(inst *data.ScaleInstance, ids []string) bool {
	if len(ids) == 0 {
		return true
	}
	id := modeIdOf(inst)
	for _, want := range ids {
		if want == id {
			return true
		}
	}
	return false
}

// FindNotesInScales — 查找一组音符共同属于哪些调式。
// 每个结果 noteDegrees 按输入顺序记录度数与变音。
func FindNotesInScales(notePianoKeyIds []int, opts *NotesInScalesOptions) []NotesInScale {
	var ids []string
	if opts != nil {
		ids = opts.ScaleModeIds
	}
	out := []NotesInScale{}
	for instanceIndex := range data.ScaleInstances {
		inst := &data.ScaleInstances[instanceIndex]
		if !modeAllowed(inst, ids) {
			continue
		}
		noteDegrees := make([]NoteDegree, 0, len(notePianoKeyIds))
		all := true
		for _, pianoKeyId := range notePianoKeyIds {
			if pianoKeyId < 0 || pianoKeyId > 11 {
				all = false
				break
			}
			degree := inst.PianoKeyIdToDegree[pianoKeyId]
			if degree == -1 {
				all = false
				break
			}
			alter := 0
			if inst.DegreeAlterations[degree-1] != -1 {
				alter = inst.DegreeAlterations[degree-1]
			}
			noteDegrees = append(noteDegrees, NoteDegree{PianoKeyId: pianoKeyId, Degree: degree, Alter: alter})
		}
		if all {
			out = append(out, NotesInScale{NoteDegrees: noteDegrees, Instance: inst})
		}
	}
	return out
}

// AreNotesInScale — 一组音符是否全部属于指定调式。
func AreNotesInScale(notePianoKeyIds []int, rootPianoKeyId int, scaleModeId string) bool {
	for instanceIndex := range data.ScaleInstances {
		inst := &data.ScaleInstances[instanceIndex]
		if inst.PianoKeyIdRoot == rootPianoKeyId && modeIdOf(inst) == scaleModeId {
			for _, pianoKeyId := range notePianoKeyIds {
				if pianoKeyId < 0 || pianoKeyId > 11 || inst.PianoKeyIdToDegree[pianoKeyId] == -1 {
					return false
				}
			}
			return true
		}
	}
	return false
}

// FindNoteDegreeInAllScales — 单音在所有调式中的级数（自动排除该音为根音的调）。
func FindNoteDegreeInAllScales(pianoKeyId int, opts *NotesInScalesOptions) []NoteDegreeInScale {
	var ids []string
	if opts != nil {
		ids = opts.ScaleModeIds
	}
	out := []NoteDegreeInScale{}
	for instanceIndex := range data.ScaleInstances {
		inst := &data.ScaleInstances[instanceIndex]
		if !modeAllowed(inst, ids) {
			continue
		}
		if inst.PianoKeyIdRoot == pianoKeyId {
			continue
		}
		if pianoKeyId < 0 || pianoKeyId > 11 {
			continue
		}
		degree := inst.PianoKeyIdToDegree[pianoKeyId]
		if degree == -1 {
			continue
		}
		alter := 0
		if inst.DegreeAlterations[degree-1] != -1 {
			alter = inst.DegreeAlterations[degree-1]
		}
		out = append(out, NoteDegreeInScale{Degree: degree, Alter: alter, Instance: inst})
	}
	return out
}

// FindNoteDegreeInScale — 单音在指定调式中的级数；不在调内返回 false。
func FindNoteDegreeInScale(pianoKeyId int, rootPianoKeyId int, scaleModeId string) (int, bool) {
	for instanceIndex := range data.ScaleInstances {
		inst := &data.ScaleInstances[instanceIndex]
		if inst.PianoKeyIdRoot == rootPianoKeyId && modeIdOf(inst) == scaleModeId {
			if pianoKeyId < 0 || pianoKeyId > 11 {
				return 0, false
			}
			degree := inst.PianoKeyIdToDegree[pianoKeyId]
			if degree == -1 {
				return 0, false
			}
			return degree, true
		}
	}
	return 0, false
}

// normalizeDegree — 复音程归一（0/1→1；8-14→-7）。
func normalizeDegree(degree int) int {
	if degree == 0 || degree == 1 {
		return 1
	}
	if degree >= 8 && degree <= 14 {
		return degree - 7
	}
	return degree
}

// FindScaleByDegreePositions — 度数位置约束查找调式。
// 与 FindNotesInScales 的区别：这里指定「度数位置」（根音是 C、三度是 E），
// 而非仅音符组合。
func FindScaleByDegreePositions(constraints []DegreePositionConstraint) []ScaleData {
	if len(constraints) == 0 {
		return []ScaleData{}
	}
	constraintMap := map[int]int{}
	for _, constraint := range constraints {
		degree := normalizeDegree(constraint.As)
		if degree >= 1 && degree <= 7 {
			constraintMap[degree] = constraint.PianoKeyId
		}
	}
	out := []ScaleData{}
	for instanceIndex := range data.ScaleInstances {
		inst := &data.ScaleInstances[instanceIndex]
		match := true
		for degree, expected := range constraintMap {
			// TS 语义：缺度在表里是 null，与任何期望值都不相等（含 -1 输入）
			actual := inst.DegreeToPianoKeyId[degree-1]
			if actual == -1 || actual != expected {
				match = false
				break
			}
		}
		if match {
			ids := make([]int, len(inst.PianoKeyIds))
			copy(ids, inst.PianoKeyIds)
			sorted := make([]int, len(inst.PianoKeyIdsSorted))
			copy(sorted, inst.PianoKeyIdsSorted)
			out = append(out, ScaleData{
				RootNotePianoKey:         inst.PianoKeyIdRoot,
				ScaleModeId:              modeIdOf(inst),
				NotesPianoKeyList:        ids,
				OrderedNotesPianoKeyList: sorted,
			})
		}
	}
	return out
}
