// Package chord — 和弦（rootPianoKeyId + chordFormulaId + 变换面板）。
//
// 核心设计（对齐 typescript/Chord）：和弦 = 公式元数据 + transformPanel。
// transformPanel 记录用户变换（升/降/添加/省略/挂留），最终音程面板 =
// 公式 degreeToIntervalMap + transformPanel。记谱符号由 baseSymbol +
// 变换面板直接推导（cls_getScoreSymbol 的 sus 检测与分组规则 1:1 移植）。
package chord

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	data "github.com/guohub8080/music12/go/v5/data"
	"github.com/guohub8080/music12/go/v5/interval"
	"github.com/guohub8080/music12/go/v5/note"
)

// TransformPanel — 度数 → 变换值（""=未设 | "omit" | 音程类型 maj/min/p/aug/dim）。
// 值为音程类型时按 set 语义写入（maj/min/p 也进 scoreSymbol 的 adds 桶）。
type TransformPanel map[int]string

// IntervalEntry — intervalList 元素（类型 + 度数）。
type IntervalEntry struct {
	Type   string
	Degree int
}

// Chord — 和弦实例。
type Chord struct {
	// 根音的钢琴键 ID (0-11)
	RootPianoKeyId int

	meta      *data.ChordFormulaData
	transform TransformPanel
}

var reDegree = regexp.MustCompile(`^([#b]?)([0-9]+)([#b]?)$`)

// NewChord — 构造和弦（TS: new Chord(rootPianoKeyId, chordFormulaId)）。
func NewChord(rootPianoKeyId int, chordFormulaId string) (*Chord, error) {
	if rootPianoKeyId < 0 || rootPianoKeyId > 11 {
		return nil, fmt.Errorf("rootPianoKeyId must be between 0 and 11")
	}
	for formulaIndex := range data.ChordFormulas {
		formula := &data.ChordFormulas[formulaIndex]
		if formula.Id == chordFormulaId {
			return &Chord{RootPianoKeyId: rootPianoKeyId, meta: formula, transform: TransformPanel{}}, nil
		}
	}
	return nil, fmt.Errorf("Chord formula metadata not found: %q", chordFormulaId)
}

// ChordFormulaId — 和弦公式 ID。
func (chord *Chord) ChordFormulaId() string { return chord.meta.Id }

// BaseSymbol — 基础符号（不含变换；maj3 为空串）。
func (chord *Chord) BaseSymbol() string { return chord.meta.ScoreDisplay }

// CnName — 和弦中文名称。
func (chord *Chord) CnName() string { return chord.meta.CnName }

// Name — 英文名称。
func (chord *Chord) Name() string { return chord.meta.Name }

// BaseIntervalList — 基础音程列表（不含变换）。
func (chord *Chord) BaseIntervalList() []data.IntervalRef { return chord.meta.IntervalList }

// SemitonesList — 基础半音列表（不含变换）。
func (chord *Chord) SemitonesList() []int { return chord.meta.SemitonesList }

// defaultInterval — 数字路径默认音程类型；度数不在表内返回 ""（静默 no-op，
// 对齐 TS cls_setChordDegree 数字路径无校验的实测行为：set(8) 不报错）。
func defaultInterval(degree int) string {
	switch degree {
	case 2, 3, 6, 7, 9, 13:
		return "maj"
	case 4, 5, 11:
		return "p"
	default:
		return ""
	}
}

// Set — 字符串度数输入："2" "#2" "2#" "b2" "B2"（# 和 b 不区分大小写和位置）。
// 合法度数 ∈ {2,3,4,5,6,7,9,11,13}；升降规则：maj+#→aug，maj+b→min，p+#→aug，p+b→dim。
func (chord *Chord) Set(input string) (*Chord, error) {
	normalized := strings.ReplaceAll(strings.ToUpper(input), "B", "b")
	match := reDegree.FindStringSubmatch(normalized)
	if match == nil {
		return chord, fmt.Errorf("Invalid degree input: %q", input)
	}
	degree, err := strconv.Atoi(match[2])
	if err != nil {
		return chord, fmt.Errorf("Invalid degree input: %q", input)
	}
	switch degree {
	case 2, 3, 4, 5, 6, 7, 9, 11, 13:
	default:
		return chord, fmt.Errorf("Invalid degree: %d", degree)
	}
	defaultType := defaultInterval(degree)
	hasSharp := match[1] == "#" || match[3] == "#"
	hasFlat := match[1] == "b" || match[3] == "b"
	var intervalType string
	switch {
	case hasSharp:
		intervalType = "aug"
	case hasFlat:
		if defaultType == "maj" {
			intervalType = "min"
		} else {
			intervalType = "dim"
		}
	default:
		intervalType = defaultType
	}
	chord.transform[degree] = intervalType
	return chord, nil
}

// SetNum — 数字度数输入（TS set(7) 等）。无校验：表外度数写入空值即 no-op。
func (chord *Chord) SetNum(degree int) *Chord {
	chord.transform[degree] = defaultInterval(degree)
	return chord
}

// SetOmit — 省略指定度数的音（无校验，动态键照写——omit(8) 记谱为 "(omit8)"）。
func (chord *Chord) SetOmit(degree int) *Chord {
	chord.transform[degree] = "omit"
	return chord
}

// SetSus — 挂留：省略 3 度；susNum==2 加大二度，否则加纯四度（对齐 TS 无校验）。
func (chord *Chord) SetSus(susNum int) *Chord {
	chord.transform[3] = "omit"
	if susNum == 2 {
		chord.transform[2] = "maj"
	} else {
		chord.transform[susNum] = "p"
	}
	return chord
}

// ClearTransform — 清空所有变换。
func (chord *Chord) ClearTransform() { chord.transform = TransformPanel{} }

// TransformPanel — 当前变换面板（副本）。
func (chord *Chord) TransformPanel() TransformPanel {
	panelCopy := TransformPanel{}
	for degree, intervalType := range chord.transform {
		panelCopy[degree] = intervalType
	}
	return panelCopy
}

// IsTransformed — 是否有变换（任一槽位非空）。
func (chord *Chord) IsTransformed() bool {
	for _, intervalType := range chord.transform {
		if intervalType != "" {
			return true
		}
	}
	return false
}

// IntervalPanel — 应用变换后的音程面板：公式 degreeToIntervalMap + transformPanel。
// omit 的度数从面板移除（对齐 TS void 语义）。
func (chord *Chord) IntervalPanel() map[int]string {
	panel := map[int]string{}
	for degree, intervalType := range chord.meta.DegreeToInterval {
		panel[degree] = intervalType
	}
	for _, degree := range sortedKeys(chord.transform) {
		intervalType := chord.transform[degree]
		if intervalType == "omit" || intervalType == "" {
			delete(panel, degree)
		} else {
			panel[degree] = intervalType
		}
	}
	return panel
}

// IntervalList — 应用变换后的音程列表（按度数升序）。
func (chord *Chord) IntervalList() []IntervalEntry {
	panel := chord.IntervalPanel()
	var intervalEntries []IntervalEntry
	for _, degree := range sortedKeys(panel) {
		if intervalType := panel[degree]; intervalType != "" && degree >= 2 && degree <= 13 {
			intervalEntries = append(intervalEntries, IntervalEntry{Type: intervalType, Degree: degree})
		}
	}
	return intervalEntries
}

// PianoKeyIds — 钢琴键 ID 列表（按度数顺序，已去重保序）。
// 依据音程面板逐项构造 Interval 取半音；表外 (type, degree) 组合返回错误
// （对齐 TS getter 抛错行为）。
func (chord *Chord) PianoKeyIds() ([]int, error) {
	panel := chord.IntervalPanel()
	pianoKeyIds := []int{chord.RootPianoKeyId}
	for _, degree := range sortedKeys(panel) {
		intervalType := panel[degree]
		if intervalType == "" {
			continue
		}
		intervalValue, err := interval.NewInterval(intervalType, degree)
		if err != nil {
			return nil, err
		}
		pianoKeyIds = append(pianoKeyIds, (chord.RootPianoKeyId+intervalValue.SemitoneGap)%12)
	}
	return uniq(pianoKeyIds), nil
}

// PianoKeyIdsSorted — 钢琴键 ID 列表（按音高排序）。
func (chord *Chord) PianoKeyIdsSorted() ([]int, error) {
	pianoKeyIds, err := chord.PianoKeyIds()
	if err != nil {
		return nil, err
	}
	sortedIds := append([]int(nil), pianoKeyIds...)
	sort.Ints(sortedIds)
	return sortedIds, nil
}

// NotesNum — 和弦音符数量。
func (chord *Chord) NotesNum() (int, error) {
	pianoKeyIds, err := chord.PianoKeyIds()
	if err != nil {
		return 0, err
	}
	return len(pianoKeyIds), nil
}

// ScoreSymbol — 乐谱符号（含变换）。分组顺序 add → # → b → omit，组内度数升序，
// 组间分号连接，整体括号包裹；sus 检测（omit3+add2/add4）优先。
func (chord *Chord) ScoreSymbol() string {
	transform := chord.transform
	_, has2 := transform[2]
	_, has4 := transform[4]
	hasOmit3 := transform[3] == "omit"
	hasAdd2 := has2 && transform[2] != "omit" && transform[2] != ""
	hasAdd4 := has4 && transform[4] != "omit" && transform[4] != ""

	susPrefix := ""
	skip := map[int]bool{}
	if hasOmit3 {
		switch {
		case hasAdd2 && hasAdd4:
			susPrefix, skip[2], skip[3] = "sus2", true, true
		case hasAdd2:
			susPrefix, skip[2], skip[3] = "sus2", true, true
		case hasAdd4:
			susPrefix, skip[3], skip[4] = "sus4", true, true
		}
	}

	var adds, omits, sharps, flats []int
	hasTransform := false
	for _, degree := range sortedKeys(transform) {
		intervalType := transform[degree]
		if intervalType == "" {
			continue
		}
		hasTransform = true
		if skip[degree] {
			continue
		}
		switch intervalType {
		case "omit":
			omits = append(omits, degree)
		case "aug":
			sharps = append(sharps, degree)
		case "dim":
			flats = append(flats, degree)
		default:
			adds = append(adds, degree)
		}
	}

	if !hasTransform {
		return chord.meta.ScoreDisplay
	}

	joinDegrees := func(degrees []int) string {
		partStrings := make([]string, len(degrees))
		for partIndex, degreeNum := range degrees {
			partStrings[partIndex] = strconv.Itoa(degreeNum)
		}
		return strings.Join(partStrings, ",")
	}
	var groups []string
	if len(adds) > 0 {
		groups = append(groups, "add"+joinDegrees(adds))
	}
	if len(sharps) > 0 {
		partStrings := make([]string, len(sharps))
		for partIndex, degree := range sharps {
			partStrings[partIndex] = "#" + strconv.Itoa(degree)
		}
		groups = append(groups, strings.Join(partStrings, ","))
	}
	if len(flats) > 0 {
		partStrings := make([]string, len(flats))
		for partIndex, degree := range flats {
			partStrings[partIndex] = "b" + strconv.Itoa(degree)
		}
		groups = append(groups, strings.Join(partStrings, ","))
	}
	if len(omits) > 0 {
		groups = append(groups, "omit"+joinDegrees(omits))
	}

	if susPrefix != "" {
		if len(groups) > 0 {
			return susPrefix + "(" + strings.Join(groups, ";") + ")"
		}
		return susPrefix
	}
	if len(groups) == 0 {
		return chord.meta.ScoreDisplay
	}
	return chord.meta.ScoreDisplay + "(" + strings.Join(groups, ";") + ")"
}

// NotesByPianoKeyId — 该钢琴键的常用拼法音符（isNormal 过滤，白键 1 个黑键 2 个）。
func NotesByPianoKeyId(pianoKeyId int, octave int) []*note.Note {
	var notesResult []*note.Note
	for noteIndex := range data.Notes {
		noteData := &data.Notes[noteIndex]
		if noteData.PianoKeyId == pianoKeyId && noteData.IsNormal {
			if createdNote, err := note.NewNote(noteData.Step, noteData.Alter, octave); err == nil {
				notesResult = append(notesResult, createdNote)
			}
		}
	}
	return notesResult
}

// GetRootNotes — 根音的全部常用拼法。
func (chord *Chord) GetRootNotes(octave int) []*note.Note {
	return NotesByPianoKeyId(chord.RootPianoKeyId, octave)
}

// GetNotesList — 各 pianoKeyId 的第一个常用拼法音符。
func (chord *Chord) GetNotesList(octave int) ([]*note.Note, error) {
	pianoKeyIds, err := chord.PianoKeyIds()
	if err != nil {
		return nil, err
	}
	var notesResult []*note.Note
	for _, pianoKeyId := range pianoKeyIds {
		if notesList := NotesByPianoKeyId(pianoKeyId, octave); len(notesList) > 0 {
			notesResult = append(notesResult, notesList[0])
		}
	}
	return notesResult, nil
}

// SimpleDescription — 如 "C4,E4,G4"（默认八度 4）。
func (chord *Chord) SimpleDescription() (string, error) {
	notes, err := chord.GetNotesList(4)
	if err != nil {
		return "", err
	}
	partStrings := make([]string, len(notes))
	for noteIndex, currentNote := range notes {
		partStrings[noteIndex] = currentNote.SimpleDescription()
	}
	return strings.Join(partStrings, ","), nil
}

func sortedKeys(panel map[int]string) []int {
	keys := make([]int, 0, len(panel))
	for key := range panel {
		keys = append(keys, key)
	}
	sort.Ints(keys)
	return keys
}

func uniq(values []int) []int {
	seen := map[int]bool{}
	result := make([]int, 0, len(values))
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}
