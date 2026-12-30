// Package scale — v6.0 音阶第二层（客观琴键合成层）与第三层（ScaleSpelling）下探入口。
//
// 行为基准：typescript/Scale/cls/ScaleClass.ts + spec/05-scale.md。
// 零实例表依赖：纯由第一层 45 唯一 ScaleMode 半音模板模 12 加法 + keymask.Rotate 实时合成。
package scale

import (
	"errors"
	"fmt"
	"sort"

	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/keymask"
	"github.com/guohub8080/music12/go/v6/scalemode"
)

// Scale — 第二层客观琴键音阶实例（纯 pianoKeyId 域，零五线谱升降号统计）。
type Scale struct {
	rootPianoKeyId     int
	scaleModeId        string
	profileId          string
	mode               *data.ScaleModeData
	profile            *data.ScaleProfileData
	profiles           []*data.ScaleProfileData
	pianoKeyIds        []int
	pianoKeyIdsSorted  []int
	keyMask            uint16
	degreeToPianoKeyId [7]int  // -1 = 缺度
	pianoKeyIdToDegree [12]int // -1 = 非调内

	spellingsCached bool
	spellingsCache  []ScaleSpelling
}

// New — 构造第二层客观琴键音阶（root 0–11；modeOrProfileId 兼容 45 结构 ID、63 档案 ID 与 3 个古典上下行别名）。
func New(rootPianoKeyId int, modeOrProfileId string) (*Scale, error) {
	if rootPianoKeyId < 0 || rootPianoKeyId > 11 {
		return nil, errors.New("rootPianoKeyId must be between 0 and 11")
	}
	canonicalModeId, err := scalemode.ResolveScaleModeId(modeOrProfileId)
	if err != nil {
		return nil, err
	}
	activeProfileId, err := scalemode.ResolveScaleProfileId(modeOrProfileId)
	if err != nil {
		return nil, err
	}
	modeMeta, err := scalemode.MetaById(canonicalModeId)
	if err != nil {
		return nil, err
	}
	activeProfile, err := scalemode.GetScaleProfileById(activeProfileId)
	if err != nil {
		return nil, err
	}
	allProfiles, err := scalemode.GetScaleProfiles(canonicalModeId)
	if err != nil {
		return nil, err
	}

	s := &Scale{
		rootPianoKeyId: rootPianoKeyId,
		scaleModeId:    canonicalModeId,
		profileId:      activeProfileId,
		mode:           modeMeta,
		profile:        activeProfile,
		profiles:       allProfiles,
		keyMask:        keymask.Rotate(modeMeta.BaseKeyMask, rootPianoKeyId),
	}
	for i := range s.degreeToPianoKeyId {
		s.degreeToPianoKeyId[i] = -1
	}
	for i := range s.pianoKeyIdToDegree {
		s.pianoKeyIdToDegree[i] = -1
	}

	ids := make([]int, 0, modeMeta.NotesNum)
	for d := 1; d <= 7; d++ {
		semi := modeMeta.DegreeSemitones[d-1]
		if semi < 0 {
			continue
		}
		pk := (rootPianoKeyId + semi) % 12
		ids = append(ids, pk)
		s.degreeToPianoKeyId[d-1] = pk
		s.pianoKeyIdToDegree[pk] = d
	}
	sortedIds := append([]int(nil), ids...)
	sort.Ints(sortedIds)
	s.pianoKeyIds = ids
	s.pianoKeyIdsSorted = sortedIds
	return s, nil
}

// NewScale — New 的兼容别名构造器。
func NewScale(rootPianoKeyId int, modeOrProfileId string) (*Scale, error) {
	return New(rootPianoKeyId, modeOrProfileId)
}

// ==================== 第二层属性 ====================

func (s *Scale) RootPianoKeyId() int                { return s.rootPianoKeyId }
func (s *Scale) ScaleModeId() string                { return s.scaleModeId }
func (s *Scale) ProfileId() string                  { return s.profileId }
func (s *Scale) Mode() *data.ScaleModeData          { return s.mode }
func (s *Scale) Profile() *data.ScaleProfileData    { return s.profile }
func (s *Scale) Profiles() []*data.ScaleProfileData { return s.profiles }
func (s *Scale) ModeName() string                   { return s.profile.CnName }
func (s *Scale) TonicQuality() string               { return s.mode.TonicQuality }
func (s *Scale) KeyMask() uint16                    { return s.keyMask }

// PianoKeyIds — 按度数顺序（1–7 紧凑键集副本）。
func (s *Scale) PianoKeyIds() []int {
	out := make([]int, len(s.pianoKeyIds))
	copy(out, s.pianoKeyIds)
	return out
}

// PianoKeyIdsSorted — 按音高类数值升序键集副本。
func (s *Scale) PianoKeyIdsSorted() []int {
	out := make([]int, len(s.pianoKeyIdsSorted))
	copy(out, s.pianoKeyIdsSorted)
	return out
}

// DegreeToPianoKeyId — 1–7 度 → 琴键 0–11（缺度为 nil）。
func (s *Scale) DegreeToPianoKeyId() map[int]*int {
	out := make(map[int]*int, 7)
	for d := 1; d <= 7; d++ {
		if pk := s.degreeToPianoKeyId[d-1]; pk >= 0 {
			v := pk
			out[d] = &v
		} else {
			out[d] = nil
		}
	}
	return out
}

// PianoKeyIdToDegree — 琴键 0–11 → 1–7 度（非调内键为 nil）。
func (s *Scale) PianoKeyIdToDegree() map[int]*int {
	out := make(map[int]*int, 12)
	for pk := 0; pk < 12; pk++ {
		if d := s.pianoKeyIdToDegree[pk]; d > 0 {
			v := d
			out[pk] = &v
		} else {
			out[pk] = nil
		}
	}
	return out
}

// DegreeAlterations — 1–7 度相对自然大调同度的半音差（槽 0 恒 0，缺度为 nil）。
func (s *Scale) DegreeAlterations() [7]*int {
	var out [7]*int
	for i := 0; i < 7; i++ {
		if s.mode.DegreeSemitones[i] < 0 {
			out[i] = nil
		} else {
			v := s.mode.DegreeAlterations[i]
			out[i] = &v
		}
	}
	return out
}

// DegreeToPianoKeyIdAt — 度数 (1–7) → 琴键；-1 表示缺度或越界。
func (s *Scale) DegreeToPianoKeyIdAt(degree int) int {
	if degree < 1 || degree > 7 {
		return -1
	}
	return s.degreeToPianoKeyId[degree-1]
}

// PianoKeyIdToDegreeAt — 琴键 (0–11) → 度数 (1–7)；-1 表示非调内。
func (s *Scale) PianoKeyIdToDegreeAt(pianoKeyId int) int {
	if pianoKeyId < 0 || pianoKeyId > 11 {
		return -1
	}
	return s.pianoKeyIdToDegree[pianoKeyId]
}

// DegreeAlterationsAt — 度数 (1–7) 相对自然大调同度半音差；缺度或越界返回 0。
func (s *Scale) DegreeAlterationsAt(degree int) int {
	if degree < 1 || degree > 7 || s.mode.DegreeSemitones[degree-1] < 0 {
		return 0
	}
	return s.mode.DegreeAlterations[degree-1]
}

// ==================== 第二层度数与键位查询 ====================

// HasPianoKeyId — 检查指定钢琴键是否在调内。
func (s *Scale) HasPianoKeyId(pianoKeyId int) bool {
	return s.PianoKeyIdToDegreeAt(pianoKeyId) != -1
}

// GetDegreeByPianoKeyId — 键 → 级数 (1–7)；调外返回 -1。
func (s *Scale) GetDegreeByPianoKeyId(pianoKeyId int) int {
	return s.PianoKeyIdToDegreeAt(pianoKeyId)
}

// GetDegreeAndAlter — 键 → (级数, 相对自然大调半音差, ok)。
func (s *Scale) GetDegreeAndAlter(pianoKeyId int) (degree int, alter int, ok bool) {
	foundDegree := s.PianoKeyIdToDegreeAt(pianoKeyId)
	if foundDegree == -1 {
		return 0, 0, false
	}
	return foundDegree, s.DegreeAlterationsAt(foundDegree), true
}

// GetPianoKeyIdByDegree — 级数 (1–7) → 键；缺度或越界返回 error。
func (s *Scale) GetPianoKeyIdByDegree(degree int) (int, error) {
	pk := s.DegreeToPianoKeyIdAt(degree)
	if pk == -1 {
		return 0, fmt.Errorf("Degree %d not found in scale", degree)
	}
	return pk, nil
}

// GetAlterByDegree — 级数 → 相对自然大调半音差（缺度返回 0）。
func (s *Scale) GetAlterByDegree(degree int) int {
	return s.DegreeAlterationsAt(degree)
}

// GetNoteByIntervalNum — 按度数（支持跨八度复音程如 9）取第二层键位与八度；缺度返回 ok=false。
func (s *Scale) GetNoteByIntervalNum(num int) (pianoKeyId int, octave int, ok bool) {
	rem := (((num - 1) % 7) + 7) % 7
	normalizedDegree := rem + 1
	octaveOffset := (num - 1 - rem) / 7
	pk := s.DegreeToPianoKeyIdAt(normalizedDegree)
	if pk == -1 {
		return 0, 0, false
	}
	return pk, octaveOffset, true
}

// ==================== 顺阶和弦（递增 MIDI 合成 + 原位优先） ====================

func (s *Scale) degreeChord(scaleDegree int, seventh bool) ([]chord.ChordFindResult, error) {
	if scaleDegree < 1 || scaleDegree > 7 {
		return nil, errors.New("scaleDegree must be between 1 and 7")
	}
	rootKey := s.DegreeToPianoKeyIdAt(scaleDegree)
	if rootKey == -1 {
		return nil, fmt.Errorf("Degree %d not found in scale", scaleDegree)
	}

	ids := s.pianoKeyIds
	startIdx := -1
	for i, pk := range ids {
		if pk == rootKey {
			startIdx = i
			break
		}
	}
	if startIdx < 0 {
		return nil, fmt.Errorf("Degree %d not found in scale", scaleDegree)
	}

	length := len(ids)
	keyIds := []int{
		ids[startIdx],
		ids[(startIdx+2)%length],
		ids[(startIdx+4)%length],
	}
	if seventh {
		keyIds = append(keyIds, ids[(startIdx+6)%length])
	}

	// 从该级 rootKey 起向上单调递增合成 MIDI，确保自身读法 IsRootPosition == true
	midiList := make([]int, len(keyIds))
	for i, pk := range keyIds {
		midiList[i] = rootKey + 48 + ((pk-rootKey+12)%12+12)%12
	}

	results, err := chord.FindChord(midiList, nil)
	if err != nil {
		return nil, err
	}
	chords := make([]chord.ChordFindResult, 0, len(results))
	for _, r := range results {
		if r.Type == "chord" {
			chords = append(chords, r.ChordFindResult)
		}
	}
	sort.SliceStable(chords, func(i, j int) bool {
		if chords[i].IsRootPosition != chords[j].IsRootPosition {
			return chords[i].IsRootPosition
		}
		return false
	})
	return chords, nil
}

// GetScaleDegreeChord3 — 指定音级的顺阶三和弦（原位读法排前）。
func (s *Scale) GetScaleDegreeChord3(scaleDegree int) ([]chord.ChordFindResult, error) {
	return s.degreeChord(scaleDegree, false)
}

// GetScaleDegreeChord7 — 指定音级的顺阶七和弦（原位读法排前）。
func (s *Scale) GetScaleDegreeChord7(scaleDegree int) ([]chord.ChordFindResult, error) {
	return s.degreeChord(scaleDegree, true)
}

func (s *Scale) degreeChordNames(seventh bool) ([]string, error) {
	names := []string{}
	for d := 1; d <= 7; d++ {
		rootKey := s.DegreeToPianoKeyIdAt(d)
		if rootKey == -1 {
			continue
		}
		var results []chord.ChordFindResult
		var err error
		if seventh {
			results, err = s.GetScaleDegreeChord7(d)
		} else {
			results, err = s.GetScaleDegreeChord3(d)
		}
		if err != nil {
			return nil, err
		}
		for _, r := range results {
			if r.RootPianoKeyId == rootKey {
				names = append(names, r.ChordName)
				break
			}
		}
	}
	return names, nil
}

// Chord3OfDegreesList — 1–7 级顺阶三和弦名列表（缺度自动跳过）。
func (s *Scale) Chord3OfDegreesList() ([]string, error) { return s.degreeChordNames(false) }

// Chord7OfDegreesList — 1–7 级顺阶七和弦名列表（缺度自动跳过）。
func (s *Scale) Chord7OfDegreesList() ([]string, error) { return s.degreeChordNames(true) }

// NewScaleFromHashEntry — 从精简 ScaleHashEntry 构造第二层 Scale 实例。
func NewScaleFromHashEntry(entry data.ScaleHashEntry) (*Scale, error) {
	return New(entry.RootPianoKeyId, entry.ScaleModeId)
}

// ==================== 调式 key 辅助（modeMetaMap 移植） ====================

var abbrAlias = map[string]string{
	"MAJ": "NATURAL_MAJOR", "ION": "IONIAN", "DOR": "DORIAN",
	"PHR": "PHRYGIAN", "LYD": "LYDIAN", "MLY": "MIXOLYDIAN",
	"MIN": "NATURAL_MINOR", "AEO": "AEOLIAN", "LOC": "LOCRIAN",
	"HMAJ": "HARMONIC_MAJOR", "MMAJ": "MELODIC_MAJOR_DESCENDING",
	"HMIN": "HARMONIC_MINOR", "MMIN": "MELODIC_MINOR_ASCENDING",
	"CG": "GONG", "CS": "SHANG", "CJ": "JUE", "CZ": "ZHI", "CY": "YU",
}

// ResolveModeKey — 支持 45 唯一结构 ID、63 档案 ID、上下行便利别名与缩写。
func ResolveModeKey(modeKey string) (string, error) {
	if _, err := scalemode.GetScaleProfileById(modeKey); err == nil {
		return modeKey, nil
	}
	if resolved, err := scalemode.ResolveScaleProfileId(modeKey); err == nil {
		return resolved, nil
	}
	if full, ok := abbrAlias[modeKey]; ok {
		return full, nil
	}
	return "", fmt.Errorf("Invalid modeKey: %q.", modeKey)
}

// GetModeNameByModeKey — 调式中文/通用名。
func GetModeNameByModeKey(modeKey string) (string, error) {
	pid, err := ResolveModeKey(modeKey)
	if err != nil {
		return "", err
	}
	p, err := scalemode.GetScaleProfileById(pid)
	if err != nil {
		return "", err
	}
	return p.CnName, nil
}

// GetModeTypeByModeKey — 调式一级主和弦性质（tonicQuality）。
func GetModeTypeByModeKey(modeKey string) (string, error) {
	pid, err := ResolveModeKey(modeKey)
	if err != nil {
		return "", err
	}
	m, err := scalemode.MetaById(pid)
	if err != nil {
		return "", err
	}
	return m.TonicQuality, nil
}

// GetIntervalListByModeKey — 调式 2–7 度音程列表（缺度为 {Type:"", Num:0}）。
func GetIntervalListByModeKey(modeKey string) ([]data.IntervalRef, error) {
	pid, err := ResolveModeKey(modeKey)
	if err != nil {
		return nil, err
	}
	m, err := scalemode.MetaById(pid)
	if err != nil {
		return nil, err
	}
	out := make([]data.IntervalRef, 6)
	copy(out, m.DegreeIntervals[1:])
	return out, nil
}
