// Package scale — 调式类（Scale）移植。
//
// 行为基准：typescript/Scale/cls/ScaleClass.ts(7 快照）。
// 数据驱动：data.ScaleInstances（756 条烘焙实例，含拼写行）。
package scale

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/guohub8080/music12/go/v5/chord"
	"github.com/guohub8080/music12/go/v5/data"
	"github.com/guohub8080/music12/go/v5/find"
	"github.com/guohub8080/music12/go/v5/note"
)

// SEMI_OF_STEP — 本位字母半音位（alter 推导用：step+键位 → 变音）
var SEMI_OF_STEP = map[string]int{"C": 0, "D": 2, "E": 4, "F": 5, "G": 7, "A": 9, "B": 11}

// Scale — 根音钢琴键 + 调式 ID 组成的调式。
type Scale struct {
	rootPianoKeyId int
	scaleModeId    string
	inst           *data.ScaleInstance
	mode           data.ScaleModeData
}

// NewScale — 构造（root 0-11；未知调式报错）。
func NewScale(rootPianoKeyId int, scaleModeId string) (*Scale, error) {
	if rootPianoKeyId < 0 || rootPianoKeyId > 11 {
		return nil, errors.New("rootPianoKeyId must be between 0 and 11")
	}
	for instanceIndex := range data.ScaleInstances {
		inst := &data.ScaleInstances[instanceIndex]
		if inst.PianoKeyIdRoot == rootPianoKeyId && data.ScaleModes[inst.ModeIdx].Id == scaleModeId {
			return &Scale{rootPianoKeyId: rootPianoKeyId, scaleModeId: scaleModeId, inst: inst, mode: data.ScaleModes[inst.ModeIdx]}, nil
		}
	}
	return nil, fmt.Errorf("Scale not found: rootPianoKeyId=%d, scaleModeId=%s", rootPianoKeyId, scaleModeId)
}

func (scale *Scale) RootPianoKeyId() int           { return scale.rootPianoKeyId }
func (scale *Scale) ScaleModeId() string           { return scale.scaleModeId }
func (scale *Scale) Instance() *data.ScaleInstance { return scale.inst }
func (scale *Scale) Mode() data.ScaleModeData      { return scale.mode }

// PianoKeyIds — 按度数顺序（1-7）。
func (scale *Scale) PianoKeyIds() []int { return scale.inst.PianoKeyIds }

// PianoKeyIdsSorted — 按音高排序。
func (scale *Scale) PianoKeyIdsSorted() []int { return scale.inst.PianoKeyIdsSorted }

// ModeName — 中文名。
func (scale *Scale) ModeName() string { return scale.mode.CnName }

// Type — 调式类型（major/minor…）。
func (scale *Scale) Type() string { return scale.mode.Type }

// DegreeToPianoKeyIdAt — 度数(1-7)→键；-1=缺度（五声）。
func (scale *Scale) DegreeToPianoKeyIdAt(degree int) int {
	if degree < 1 || degree > 7 {
		return -1
	}
	return scale.inst.DegreeToPianoKeyId[degree-1]
}

// PianoKeyIdToDegreeAt — 键(0-11)→度数；-1=不在调内。
func (scale *Scale) PianoKeyIdToDegreeAt(pianoKeyId int) int {
	if pianoKeyId < 0 || pianoKeyId > 11 {
		return -1
	}
	return scale.inst.PianoKeyIdToDegree[pianoKeyId]
}

// DegreeAlterationsAt — 度数(2-7)变音值；缺度返回 0（defaultTo 语义）。
func (scale *Scale) DegreeAlterationsAt(degree int) int {
	if degree < 1 || degree > 7 {
		return 0
	}
	alteration := scale.inst.DegreeAlterations[degree-1]
	if alteration == -1 {
		return 0
	}
	return alteration
}

// SimpleDescription — 如 "C4,D4,E4,F4,G4,A4,B4"。
func (scale *Scale) SimpleDescription() string {
	partStrings := make([]string, 0, len(scale.inst.PianoKeyIds))
	for _, pianoKeyId := range scale.inst.PianoKeyIds {
		if notesList := chord.NotesByPianoKeyId(pianoKeyId, 4); len(notesList) > 0 {
			partStrings = append(partStrings, notesList[0].SimpleDescription())
		}
	}
	return strings.Join(partStrings, ",")
}

// alterationValues — 度数 2-7 的变音值切片（缺度跳过，对应 TS values() 的 null 过滤行为差异：
// TS values() 里 null 既不进 ===0 也不进 !==0，等价于跳过）。
func (scale *Scale) alterationValues() []int {
	var alterationValues []int
	for degree := 2; degree <= 7; degree++ {
		if alteration := scale.inst.DegreeAlterations[degree-1]; alteration != -1 {
			alterationValues = append(alterationValues, alteration)
		}
	}
	return alterationValues
}

func (scale *Scale) NaturalNotesNum() int {
	count := 0
	for _, alteration := range scale.alterationValues() {
		if alteration == 0 {
			count++
		}
	}
	return count
}

func (scale *Scale) AlteredNotesNum() int {
	count := 0
	for _, alteration := range scale.alterationValues() {
		if alteration != 0 {
			count++
		}
	}
	return count
}

func (scale *Scale) SharpOrFlatNotesNum() int {
	count := 0
	for _, alteration := range scale.alterationValues() {
		if abs(alteration) == 1 {
			count++
		}
	}
	return count
}

func (scale *Scale) DoubleSharpOrFlatNotesNum() int {
	count := 0
	for _, alteration := range scale.alterationValues() {
		if abs(alteration) == 2 {
			count++
		}
	}
	return count
}

// IsTonicReplaced — 所有音符都是变化音。
func (scale *Scale) IsTonicReplaced() bool {
	return scale.AlteredNotesNum() == len(scale.inst.PianoKeyIds)
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// HasPianoKeyId — 键是否在调内。
func (scale *Scale) HasPianoKeyId(pianoKeyId int) bool {
	return scale.PianoKeyIdToDegreeAt(pianoKeyId) != -1
}

// GetDegreeByPianoKeyId — 键→度数；不在调内返回 -1（TS null）。
func (scale *Scale) GetDegreeByPianoKeyId(pianoKeyId int) int {
	return scale.PianoKeyIdToDegreeAt(pianoKeyId)
}

// GetDegreeAndAlter — 键→(度数, 变音)；不在调内 ok=false。
func (scale *Scale) GetDegreeAndAlter(pianoKeyId int) (degree int, alter int, ok bool) {
	foundDegree := scale.PianoKeyIdToDegreeAt(pianoKeyId)
	if foundDegree == -1 {
		return 0, 0, false
	}
	return foundDegree, scale.DegreeAlterationsAt(foundDegree), true
}

// GetPianoKeyIdByDegree — 度数→键；缺度抛错。
func (scale *Scale) GetPianoKeyIdByDegree(degree int) (int, error) {
	pianoKeyId := scale.DegreeToPianoKeyIdAt(degree)
	if pianoKeyId == -1 {
		return 0, fmt.Errorf("Degree %d not found in scale", degree)
	}
	return pianoKeyId, nil
}

// GetAlterByDegree — 度数→变音（defaultTo 0）。
func (scale *Scale) GetAlterByDegree(degree int) int {
	return scale.DegreeAlterationsAt(degree)
}

// ---- 拼写行（mtkit 对照三件套） ----

func (scale *Scale) findSpellingRow(step string, alter *int) (*data.ScaleSpellingRow, error) {
	wanted := 0
	if alter != nil {
		wanted = *alter
	} else {
		semi, ok := SEMI_OF_STEP[step]
		if !ok {
			return nil, fmt.Errorf("unknown step %q", step)
		}
		diff := (scale.rootPianoKeyId - semi + 12) % 12
		if diff > 6 {
			diff -= 12
		}
		wanted = diff
	}
	for rowIndex := range scale.inst.Scales {
		spellingRow := &scale.inst.Scales[rowIndex]
		if spellingRow.TonicStep == step && spellingRow.TonicAlter == wanted {
			return spellingRow, nil
		}
	}
	acc := ""
	if wanted > 0 {
		acc = strings.Repeat("♯", wanted)
	} else {
		acc = strings.Repeat("♭", -wanted)
	}
	return nil, fmt.Errorf("Scale spelling %s%s not in baked instances (excluded at generation for ≥3 double accidentals; an enharmonic root spelling exists — try another step letter)", step, acc)
}

// GetAlterSum — 调号升降号代数和（直查烘焙拼写行）。
func (scale *Scale) GetAlterSum(step string, alter ...int) (int, error) {
	var alterPtr *int
	if len(alter) > 0 {
		alterPtr = &alter[0]
	}
	row, err := scale.findSpellingRow(step, alterPtr)
	if err != nil {
		return 0, err
	}
	return row.AlterSum, nil
}

// GetAlterTimesSum — 升降号方向计数（不计重数）。
func (scale *Scale) GetAlterTimesSum(step string, alter ...int) (int, error) {
	var alterPtr *int
	if len(alter) > 0 {
		alterPtr = &alter[0]
	}
	row, err := scale.findSpellingRow(step, alterPtr)
	if err != nil {
		return 0, err
	}
	sum := 0
	for _, noteData := range row.NotesMap {
		if noteData.IsNull {
			continue
		}
		if noteData.Alter > 0 {
			sum++
		} else if noteData.Alter < 0 {
			sum--
		}
	}
	return sum, nil
}

// GetEqualRootNote — 等音替换建议（全部音带变电时返回兄弟拼写根音）。
func (scale *Scale) GetEqualRootNote(step string, alter ...int) (*note.Note, error) {
	var p *int
	if len(alter) > 0 {
		p = &alter[0]
	}
	row, err := scale.findSpellingRow(step, p)
	if err != nil {
		return nil, err
	}
	if !row.IsTonicEnharmonic {
		return note.NewNote(row.TonicStep, row.TonicAlter, 4)
	}
	for rowIndex := range scale.inst.Scales {
		candidate := &scale.inst.Scales[rowIndex]
		if candidate != row {
			return note.NewNote(candidate.TonicStep, candidate.TonicAlter, 4)
		}
	}
	return note.NewNote(row.TonicStep, row.TonicAlter, 4)
}

// ---- 顺阶和弦 ----

func (scale *Scale) degreeChord(scaleDegree int, seventh bool) ([]find.FindResult, error) {
	if scaleDegree < 1 || scaleDegree > 7 {
		return nil, errors.New("scaleDegree must be between 1 and 7")
	}
	pianoKeyIds := scale.inst.PianoKeyIds
	length := len(pianoKeyIds)
	degreeKeyAt := func(offset int) int { return pianoKeyIds[(scaleDegree-1+offset)%length] }
	picks := []int{degreeKeyAt(0), degreeKeyAt(2), degreeKeyAt(4)}
	if seventh {
		picks = append(picks, degreeKeyAt(6))
	}
	results, err := find.FindChord(picks, nil)
	if err != nil {
		return nil, err
	}
	chords := make([]find.FindResult, 0, len(results))
	for _, result := range results {
		if result.Type == "chord" {
			chords = append(chords, result)
		}
	}
	rootKeyId := degreeKeyAt(0)
	sort.SliceStable(chords, func(left, right int) bool {
		leftRank, rightRank := 1, 1
		if chords[left].Entry.PianoKeyIdRoot == rootKeyId {
			leftRank = 0
		}
		if chords[right].Entry.PianoKeyIdRoot == rootKeyId {
			rightRank = 0
		}
		return leftRank < rightRank
	})
	return chords, nil
}

// GetScaleDegreeChord3 — 该级顺阶三和弦（根音优先排序）。
func (scale *Scale) GetScaleDegreeChord3(scaleDegree int) ([]find.FindResult, error) {
	return scale.degreeChord(scaleDegree, false)
}

// GetScaleDegreeChord7 — 该级顺阶七和弦（根音优先排序）。
func (scale *Scale) GetScaleDegreeChord7(scaleDegree int) ([]find.FindResult, error) {
	return scale.degreeChord(scaleDegree, true)
}

func (scale *Scale) degreeChordNames(seventh bool) ([]string, error) {
	names := []string{}
	for degree := 1; degree <= 7; degree++ {
		if scale.DegreeToPianoKeyIdAt(degree) == -1 {
			continue
		}
		var results []find.FindResult
		var err error
		if seventh {
			results, err = scale.GetScaleDegreeChord7(degree)
		} else {
			results, err = scale.GetScaleDegreeChord3(degree)
		}
		if err != nil {
			return nil, err
		}
		for _, result := range results {
			if result.Entry.PianoKeyIdRoot == scale.DegreeToPianoKeyIdAt(degree) {
				names = append(names, result.ChordName)
				break
			}
		}
	}
	return names, nil
}

// Chord3OfDegreesList — 顺阶三和弦名列表（缺度跳过）。
func (scale *Scale) Chord3OfDegreesList() ([]string, error) { return scale.degreeChordNames(false) }

// Chord7OfDegreesList — 顺阶七和弦名列表（缺度跳过）。
func (scale *Scale) Chord7OfDegreesList() ([]string, error) { return scale.degreeChordNames(true) }

// ---- Note 查询 ----

// GetRootNotes — 根音全部常用拼法。
func (scale *Scale) GetRootNotes() []*note.Note {
	return chord.NotesByPianoKeyId(scale.rootPianoKeyId, 4)
}

// GetNoteByDegree — 该度数全部常用拼法；缺度抛错。
func (scale *Scale) GetNoteByDegree(degree int) ([]*note.Note, error) {
	pianoKeyId, err := scale.GetPianoKeyIdByDegree(degree)
	if err != nil {
		return nil, err
	}
	return chord.NotesByPianoKeyId(pianoKeyId, 4), nil
}

// GetNoteByIntervalNum — 音级数（可跨八度）→键+八度；缺度 ok=false（TS null）。
func (scale *Scale) GetNoteByIntervalNum(num int) (pianoKeyId int, octave int, ok bool) {
	normalized := (num-1)%7 + 1 // JS 语义：负数时余数带被除数符号
	octaveOffset := int(math.Floor(float64(num-1) / 7))
	if normalized < 1 || normalized > 7 {
		return 0, 0, false
	}
	resolvedPianoKeyId := scale.DegreeToPianoKeyIdAt(normalized)
	if resolvedPianoKeyId == -1 {
		return 0, 0, false
	}
	total := resolvedPianoKeyId + octaveOffset*12
	return ((total % 12) + 12) % 12, int(math.Floor(float64(total) / 12)), true
}

// NewScaleFromHashEntry — findByScaleHash 读法的惰性 Scale getter 回填。
// 放在 scale 包（而非 find 包）以避免 find→scale→find 导入环：
// scale 依赖 find（顺阶和弦），反向构造走这里。
func NewScaleFromHashEntry(entry data.ScaleHashEntry) (*Scale, error) {
	return NewScale(entry.RootPianoKeyId, entry.ScaleModeId)
}

// ---- 调式 key 工具（modeMetaMap 移植） ----

var abbrAlias = map[string]string{
	"MAJ": "NATURAL_MAJOR", "ION": "NATURAL_MAJOR", "DOR": "DORIAN",
	"PHR": "PHRYGIAN", "LYD": "LYDIAN", "MLY": "MIXOLYDIAN",
	"MIN": "NATURAL_MINOR", "AEO": "NATURAL_MINOR", "LOC": "LOCRIAN",
	"HMAJ": "HARMONIC_MAJOR", "MMAJ": "MELODIC_MAJOR_DESCENDING",
	"HMIN": "HARMONIC_MINOR", "MMIN": "MELODIC_MINOR_ASCENDING",
	"CG": "GONG", "CS": "SHANG", "CJ": "JUE", "CZ": "ZHI", "CY": "YU",
}

var modeByIdx = func() map[string]int {
	modeIndex := make(map[string]int, len(data.ScaleModes))
	for modePosition := range data.ScaleModes {
		modeIndex[data.ScaleModes[modePosition].Id] = modePosition
	}
	return modeIndex
}()

// ResolveModeKey — 全称或缩写别名 → 调式 ID。
func ResolveModeKey(modeKey string) (string, error) {
	if _, ok := modeByIdx[modeKey]; ok {
		return modeKey, nil
	}
	if full, ok := abbrAlias[modeKey]; ok {
		return full, nil
	}
	return "", fmt.Errorf("Invalid modeKey: %q.", modeKey)
}

// GetModeNameByModeKey — 调式中文名。
func GetModeNameByModeKey(modeKey string) (string, error) {
	id, err := ResolveModeKey(modeKey)
	if err != nil {
		return "", err
	}
	return data.ScaleModes[modeByIdx[id]].CnName, nil
}

// GetModeTypeByModeKey — 调式类型。
func GetModeTypeByModeKey(modeKey string) (string, error) {
	id, err := ResolveModeKey(modeKey)
	if err != nil {
		return "", err
	}
	return data.ScaleModes[modeByIdx[id]].Type, nil
}

// GetIntervalListByModeKey — 调式音程列表（缺度哨兵 {Type:"",Num:0}）。
func GetIntervalListByModeKey(modeKey string) ([]data.IntervalRef, error) {
	id, err := ResolveModeKey(modeKey)
	if err != nil {
		return nil, err
	}
	return data.ScaleModes[modeByIdx[id]].IntervalList, nil
}

// GetScaleModeMetaById — 该调式在全部 12 根音上的实例（未知 ID 抛错）。
func GetScaleModeMetaById(scaleModeId string) ([]*data.ScaleInstance, error) {
	var instances []*data.ScaleInstance
	for instanceIndex := range data.ScaleInstances {
		if data.ScaleModes[data.ScaleInstances[instanceIndex].ModeIdx].Id == scaleModeId {
			instances = append(instances, &data.ScaleInstances[instanceIndex])
		}
	}
	if len(instances) == 0 {
		return nil, fmt.Errorf("Scale mode not found: %s", scaleModeId)
	}
	return instances, nil
}
