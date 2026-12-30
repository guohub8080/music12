package chord

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/keymask"
	"github.com/guohub8080/music12/go/v6/pianokey"
)

// FindConfig — findChord 选项（v6.0，spec/06 §1.1）；零值 = 不过滤。
type FindConfig struct {
	IsStrict         bool   // 只留完全匹配（cost 0 且无变换）
	RootPianoKeyId   *int   // 指定和弦根音键位（0-11）；nil = 不限
	OnlyRootPosition bool   // 仅保留原位读法（RootPianoKeyId == BassPianoKeyId）
	Fallback         string // "" | "pcset"
}

// SetEntity — special-set 实体（与 TS restoreSet 返回形状对齐）。
type SetEntity struct {
	SetId        string            `json:"setId"`
	CnName       string            `json:"cnName"`
	Name         string            `json:"name"`
	Forte        string            `json:"forte"`
	ScoreDisplay data.ScoreDisplay `json:"scoreDisplay"`
	Offsets      []int             `json:"offsets"`
	Tags         []string          `json:"tags"`
	Root         int               `json:"root"`
	Symbol       string            `json:"symbol"`
	PianoKeyIds  []int             `json:"pianoKeyIds"`
}

// NearestInfo — 最近邻和弦实例（97 公式 × 12 根音中的等距并列者）。
type NearestInfo struct {
	FormulaId       string `json:"chordFormulaId"`
	Root            int    `json:"root"`
	TransformString string `json:"transformString"`
	MaskDistance    int    `json:"maskDistance"`
}

// PcsetResult — 集合论降级身份。
type PcsetResult struct {
	Type              string        `json:"type"`
	Level             int           `json:"level"`
	PrimeFormIds      []int         `json:"primeFormIds"`
	Forte             string        `json:"forte,omitempty"`
	CnName            string        `json:"cnName,omitempty"`
	Name              string        `json:"name,omitempty"`
	Description       string        `json:"description,omitempty"`
	Tags              []string      `json:"tags,omitempty"`
	PianoKeyIdsSorted []int         `json:"pianoKeyIdsSorted"`
	IsRootPosition    bool          `json:"isRootPosition"`
	NearestDistance   int           `json:"nearestDistance"`
	Nearests          []NearestInfo `json:"nearests,omitempty"`
}

// HashResult — 纯音高类层哈希直查结果（不含八度/低音/转位，spec/06 §2.4）。
type HashResult struct {
	Entry              data.HashEntry
	RootPianoKeyId     int
	RootPianoKeySymbol string
	FormulaId          string
	ScoreDisplay       data.ScoreDisplay
	Transform          []data.TransformKV
	Cost               float64
	Tier               int
	IsChordFormula     bool
	CnName             string
	ChordName          string
	IsExact            bool

	chordCached bool
	chordVal    *Chord
	setCached   bool
	setVal      *SetEntity
}

// Chord — 惰性还原并缓存的 *Chord 实例（set 条目返回 nil, nil）。
func (r *HashResult) Chord() (*Chord, error) {
	if r.chordCached {
		return r.chordVal, nil
	}
	c, err := RestoreChord(r.Entry)
	if err != nil {
		return nil, err
	}
	r.chordVal = c
	r.chordCached = true
	return c, nil
}

// SetEntity — 惰性还原并缓存的 *SetEntity（chord 条目返回 nil）。
func (r *HashResult) SetEntity() *SetEntity {
	if r.setCached {
		return r.setVal
	}
	r.setVal = RestoreSet(r.Entry)
	r.setCached = true
	return r.setVal
}

// ChordFindResult — 带绝对 MIDI 音高真值的和弦读法（spec/06 §1.1 / §2.4）。
type ChordFindResult struct {
	HashResult
	Type           string
	BassPianoKeyId int
	IsRootPosition bool
	IsInversion    bool
}

// FindResult — FindChord 统一判别联合结果（Type 为 "chord" 或 "pcset"）。
type FindResult struct {
	ChordFindResult
	Pcset *PcsetResult
}

type chordMaskPoolEntry struct {
	formulaId         string
	rootPianoKeyId    int
	keyMask           uint16
	pianoKeyIdsSorted []int
	pkToDegree        [12]int
}

var (
	chordHashByK  [8]map[uint16][]data.HashEntry
	chordMaskPool []chordMaskPoolEntry
)

func init() {
	for k := 0; k < 8; k++ {
		chordHashByK[k] = map[uint16][]data.HashEntry{}
	}
	for _, b := range data.ChordHash3 {
		chordHashByK[3][b.Mask] = b.Entries
	}
	for _, b := range data.ChordHash4 {
		chordHashByK[4][b.Mask] = b.Entries
	}
	for _, b := range data.ChordHash5 {
		chordHashByK[5][b.Mask] = b.Entries
	}
	for _, b := range data.ChordHash6 {
		chordHashByK[6][b.Mask] = b.Entries
	}
	for _, b := range data.ChordHash7 {
		chordHashByK[7][b.Mask] = b.Entries
	}

	// 直接从 97 条 ChordFormulas 的 BaseKeyMask 位旋转 12 根音构建轻量内存池（零 gen_nearest_chords 依赖）
	chordMaskPool = make([]chordMaskPoolEntry, 0, len(data.ChordFormulas)*12)
	for i := range data.ChordFormulas {
		meta := &data.ChordFormulas[i]
		for root := 0; root < 12; root++ {
			mask := keymask.Rotate(meta.BaseKeyMask, root)
			sortedIds := keymask.IdsFromKeyMask(mask)
			var pkToDeg [12]int
			pkToDeg[root] = 1
			for j := 0; j < len(meta.IntervalList) && j < len(meta.SemitonesList); j++ {
				pk := (root + meta.SemitonesList[j]) % 12
				pkToDeg[pk] = meta.IntervalList[j].Num
			}
			chordMaskPool = append(chordMaskPool, chordMaskPoolEntry{
				formulaId:         meta.Id,
				rootPianoKeyId:    root,
				keyMask:           mask,
				pianoKeyIdsSorted: sortedIds,
				pkToDegree:        pkToDeg,
			})
		}
	}
}

func posMod12(x int) int {
	return ((x % 12) + 12) % 12
}

// IsExactEntry — cost == 0 且无 transform。
func IsExactEntry(e data.HashEntry) bool { return e.Cost == 0 && len(e.Transform) == 0 }

// ChordNameOf — set 条目 = 符号·中文名；chord 条目 = 符号+formulaId。
func ChordNameOf(e data.HashEntry) string {
	if !e.IsChordFormula {
		return e.RootPianoKeySymbol + "·" + e.CnName
	}
	return e.RootPianoKeySymbol + e.FormulaId
}

func wrapHashEntry(e data.HashEntry) HashResult {
	return HashResult{
		Entry:              e,
		RootPianoKeyId:     e.RootPianoKeyId,
		RootPianoKeySymbol: e.RootPianoKeySymbol,
		FormulaId:          e.FormulaId,
		ScoreDisplay:       e.ScoreDisplay,
		Transform:          e.Transform,
		Cost:               e.Cost,
		Tier:               e.Tier,
		IsChordFormula:     e.IsChordFormula,
		CnName:             e.CnName,
		ChordName:          ChordNameOf(e),
		IsExact:            IsExactEntry(e),
	}
}

// FindByHash — 纯音高类集层直查（3~7 音之外返回空切片）。
func FindByHash(pianoKeyIds []int) []HashResult {
	uniq := keymask.SortedUniqueIds(pianoKeyIds)
	k := len(uniq)
	if k < 3 || k > 7 {
		return []HashResult{}
	}
	entries := chordHashByK[k][keymask.KeyMaskFromIds(uniq)]
	out := make([]HashResult, len(entries))
	for i, e := range entries {
		out[i] = wrapHashEntry(e)
	}
	return out
}

func midiListToPianoKeys(midiList []int) (int, []int, error) {
	if len(midiList) < 3 {
		return 0, nil, errors.New("Input must contain at least 3 notes.")
	}
	minMidi := midiList[0]
	for _, v := range midiList[1:] {
		if v < minMidi {
			minMidi = v
		}
	}
	bassPianoKeyId := posMod12(minMidi)
	sortedIds := keymask.SortedUniqueIds(midiList)
	if len(sortedIds) < 3 {
		return 0, nil, errors.New("Input must contain at least 3 unique notes.")
	}
	return bassPianoKeyId, sortedIds, nil
}

// FindChord — MIDI 列表 → 客观低音/原位真值读法（spec/06 §1）。
func FindChord(midiList []int, cfg *FindConfig) ([]FindResult, error) {
	if cfg == nil {
		cfg = &FindConfig{}
	}
	if cfg.RootPianoKeyId != nil {
		r := *cfg.RootPianoKeyId
		if r < 0 || r > 11 {
			return nil, errors.New("rootPianoKeyId must be an integer between 0 and 11.")
		}
	}
	bassPianoKeyId, sortedIds, err := midiListToPianoKeys(midiList)
	if err != nil {
		return nil, err
	}

	entries := FindByHash(sortedIds)
	out := []FindResult{}
	for _, hr := range entries {
		if cfg.RootPianoKeyId != nil && hr.RootPianoKeyId != *cfg.RootPianoKeyId {
			continue
		}
		if cfg.IsStrict && !hr.IsExact {
			continue
		}
		isRootPos := hr.RootPianoKeyId == bassPianoKeyId
		if cfg.OnlyRootPosition && !isRootPos {
			continue
		}
		out = append(out, FindResult{
			ChordFindResult: ChordFindResult{
				HashResult:     hr,
				Type:           "chord",
				BassPianoKeyId: bassPianoKeyId,
				IsRootPosition: isRootPos,
				IsInversion:    !isRootPos,
			},
		})
	}
	if len(out) == 0 && cfg.Fallback == "pcset" && !cfg.IsStrict {
		out = append(out, FindResult{
			ChordFindResult: ChordFindResult{Type: "pcset"},
			Pcset:           FindPcset(sortedIds),
		})
	}
	return out, nil
}

func pcsetKeyOf(ids []int) string {
	parts := make([]string, len(ids))
	for i, v := range ids {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ",")
}

func describeNearestEntry(inst chordMaskPoolEntry, inputIds []int) string {
	inSet := make(map[int]bool, len(inputIds))
	for _, pk := range inputIds {
		inSet[pk] = true
	}
	instSet := make(map[int]bool, len(inst.pianoKeyIdsSorted))
	for _, pk := range inst.pianoKeyIdsSorted {
		instSet[pk] = true
	}
	var omitted []int
	needRoot := false
	for _, pk := range inst.pianoKeyIdsSorted {
		if inSet[pk] {
			continue
		}
		deg := inst.pkToDegree[pk]
		if deg == 1 {
			needRoot = true
		} else if deg > 0 {
			omitted = append(omitted, deg)
		}
	}
	var extras []string
	for _, pk := range inputIds {
		if !instSet[pk] {
			extras = append(extras, pianokey.Symbols[pk])
		}
	}
	var parts []string
	if needRoot {
		parts = append(parts, "needRoot")
	}
	if len(omitted) > 0 {
		degStrs := make([]string, len(omitted))
		for i, d := range omitted {
			degStrs[i] = strconv.Itoa(d)
		}
		parts = append(parts, "omit"+strings.Join(degStrs, ","))
	}
	if len(extras) > 0 {
		parts = append(parts, "extra"+strings.Join(extras, ","))
	}
	if len(parts) == 0 {
		return "(完全一致)"
	}
	return strings.Join(parts, " ")
}

// FindPcset — 集合论 prime form 身份 + 最近邻标准和弦（零 NearestChords 表依赖）。
func FindPcset(ids []int) *PcsetResult {
	sorted := keymask.SortedUniqueIds(ids)
	inputMask := keymask.KeyMaskFromIds(sorted)
	pfIds := keymask.IdsFromKeyMask(keymask.PrimeFormMask(inputMask))
	res := &PcsetResult{
		Type:              "pcset",
		Level:             3,
		PrimeFormIds:      pfIds,
		PianoKeyIdsSorted: sorted,
		IsRootPosition:    false,
		NearestDistance:   1 << 30,
	}
	if named, ok := data.PcsetNameTable[pcsetKeyOf(pfIds)]; ok {
		res.Forte = named.Forte
		res.CnName = named.CnName
		res.Name = named.Name
		res.Description = named.Description
		res.Tags = named.Tags
	}
	for _, inst := range chordMaskPool {
		d := keymask.MaskDistance(inputMask, inst.keyMask)
		if d < res.NearestDistance {
			res.NearestDistance = d
			res.Nearests = nil
		}
		if d == res.NearestDistance {
			res.Nearests = append(res.Nearests, NearestInfo{
				FormulaId:       inst.formulaId,
				Root:            inst.rootPianoKeyId,
				TransformString: describeNearestEntry(inst, sorted),
				MaskDistance:    d,
			})
		}
	}
	if res.NearestDistance > 4 {
		res.Nearests = nil
	}
	return res
}

// RestoreSet — set 条目 → *SetEntity；chord 条目返回 nil。
func RestoreSet(entry data.HashEntry) *SetEntity {
	if entry.IsChordFormula {
		return nil
	}
	for i := range data.SpecialSets {
		setEntry := &data.SpecialSets[i]
		if setEntry.Id != entry.FormulaId {
			continue
		}
		pks := []int{entry.RootPianoKeyId}
		for _, off := range setEntry.Offsets {
			pks = append(pks, posMod12(entry.RootPianoKeyId+off))
		}
		sort.Ints(pks)
		return &SetEntity{
			SetId:        setEntry.Id,
			CnName:       setEntry.CnName,
			Name:         setEntry.Name,
			Forte:        setEntry.Forte,
			ScoreDisplay: setEntry.ScoreDisplay,
			Offsets:      setEntry.Offsets,
			Tags:         setEntry.Tags,
			Root:         entry.RootPianoKeyId,
			Symbol:       entry.RootPianoKeySymbol,
			PianoKeyIds:  pks,
		}
	}
	return nil
}

// RestoreChord — chord 哈希条目 → 规范 18 骨架 *Chord 实例（按 omit → sharp → flat → add 回放变换）。
func RestoreChord(entry data.HashEntry) (*Chord, error) {
	if !entry.IsChordFormula {
		return nil, nil
	}
	restored, err := UnpackFormulaToChord(entry.RootPianoKeyId, entry.FormulaId)
	if err != nil {
		return nil, err
	}
	for _, pair := range entry.Transform {
		for _, degree := range pair.Value {
			switch pair.Key {
			case "omit":
				if _, err := restored.SetOmit(degree); err != nil {
					return nil, err
				}
			case "sharp":
				if _, err := restored.Set("#" + strconv.Itoa(degree)); err != nil {
					return nil, err
				}
			case "flat":
				if _, err := restored.Set("b" + strconv.Itoa(degree)); err != nil {
					return nil, err
				}
			case "add":
				if _, err := restored.Set(degree); err != nil {
					return nil, err
				}
			default:
				return nil, fmt.Errorf("unknown transform key: %s", pair.Key)
			}
		}
	}
	return restored, nil
}

// RestoreChordIds — chord 条目 → 公式基础键集（去重升序）；set 条目返回 nil。
func RestoreChordIds(entry data.HashEntry) []int {
	if !entry.IsChordFormula {
		return nil
	}
	for i := range data.ChordFormulas {
		formula := &data.ChordFormulas[i]
		if formula.Id != entry.FormulaId {
			continue
		}
		keySet := map[int]bool{entry.RootPianoKeyId: true}
		for _, semi := range formula.SemitonesList {
			keySet[posMod12(entry.RootPianoKeyId+semi)] = true
		}
		out := make([]int, 0, len(keySet))
		for k := range keySet {
			out = append(out, k)
		}
		sort.Ints(out)
		return out
	}
	return nil
}

// RenderTransform — 变换原子 → 显示串（omit5 ♭9 ♯11 add2，空格连接；括号由调用方加）。
func RenderTransform(transform []data.TransformKV) string {
	var omits, flats, sharps, adds []int
	for _, pair := range transform {
		switch pair.Key {
		case "omit":
			omits = append(omits, pair.Value...)
		case "flat":
			flats = append(flats, pair.Value...)
		case "sharp":
			sharps = append(sharps, pair.Value...)
		case "add":
			adds = append(adds, pair.Value...)
		}
	}
	var parts []string
	for _, d := range omits {
		parts = append(parts, "omit"+strconv.Itoa(d))
	}
	for _, d := range flats {
		parts = append(parts, "♭"+strconv.Itoa(d))
	}
	for _, d := range sharps {
		parts = append(parts, "♯"+strconv.Itoa(d))
	}
	for _, d := range adds {
		parts = append(parts, "add"+strconv.Itoa(d))
	}
	return strings.Join(parts, " ")
}
