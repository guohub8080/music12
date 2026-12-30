// Package chord — v6.0 和弦三层镜像模型（18 原子骨架 + 装饰面板 → 第二层客观琴键 → 第三层 ChordSpelling）。
//
// 行为基准：typescript/Chord/cls/ChordClass.ts + spec/04-chord.md。
package chord

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/guohub8080/music12/go/v6/chordformula"
	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/interval"
	"github.com/guohub8080/music12/go/v6/keymask"
)

// TransformPanel — 相对 skeletonId 的规范装饰面板（度数 → "omit" | 音程类型 maj/min/p/aug/dim/aug+/dim-）。
type TransformPanel map[int]string

// IntervalEntry — intervalList 元素（类型 + 度数）。
type IntervalEntry struct {
	Type   string `json:"type"`
	Degree int    `json:"degree"`
}

// Chord — 第二层客观琴键和弦实例（rootPianoKeyId + 18 SkeletonId + decorations）。
type Chord struct {
	// RootPianoKeyId — 根音钢琴键 ID (0-11)，不可变。
	RootPianoKeyId int

	skeletonId  SkeletonId
	decorations TransformPanel
}

var (
	reDegree       = regexp.MustCompile(`^([#b]?)([0-9]+)([#b]?)$`)
	validDegreeSet = map[int]bool{
		2: true, 3: true, 4: true, 5: true, 6: true, 7: true, 9: true, 11: true, 13: true,
	}
)

// DefaultChordDegreeInterval — 各合法和弦度数的自然基准音程类型（2/3/6/7/9/13 → maj；4/5/11 → p）。
func DefaultChordDegreeInterval(degree int) string {
	switch degree {
	case 2, 3, 6, 7, 9, 13:
		return "maj"
	case 4, 5, 11:
		return "p"
	default:
		return ""
	}
}

// New — 构造和弦（严格只接收 18 个原子功能骨架 SkeletonId，对新建入口隐藏 97 预置词表）。
func New(rootPianoKeyId int, skeleton SkeletonId) (*Chord, error) {
	if rootPianoKeyId < 0 || rootPianoKeyId > 11 {
		return nil, fmt.Errorf("rootPianoKeyId must be between 0 and 11")
	}
	if !IsSkeletonId(string(skeleton)) {
		if presetHit := chordformula.LookupById(string(skeleton)); presetHit != nil {
			return nil, fmt.Errorf(
				"%q is not one of the 18 atomic chord skeletons. Construct from skeleton %q with .Set()/.Ext(), or use chord.FromSymbol().",
				string(skeleton),
				presetHit.SkeletonId,
			)
		}
		return nil, fmt.Errorf("Invalid chord skeleton id: %q", string(skeleton))
	}
	return &Chord{
		RootPianoKeyId: rootPianoKeyId,
		skeletonId:     skeleton,
		decorations:    TransformPanel{},
	}, nil
}

// NewChord — New 的别名构造器（同样严格只接收 18 个 SkeletonId）。
func NewChord(rootPianoKeyId int, skeleton SkeletonId) (*Chord, error) {
	return New(rootPianoKeyId, skeleton)
}

// UnpackFormulaToChord — 内部解包器：将 97 词典公式 ID 解包为规范 18 骨架 Chord 实例（供 find / restore / 向量对拍使用）。
func UnpackFormulaToChord(rootPianoKeyId int, formulaId string) (*Chord, error) {
	meta := chordformula.LookupById(formulaId)
	if meta == nil {
		return nil, fmt.Errorf("Chord formula metadata not found: %q", formulaId)
	}
	c, err := New(rootPianoKeyId, SkeletonId(meta.SkeletonId))
	if err != nil {
		return nil, err
	}
	for _, deg := range ChordDegrees {
		val := meta.Decorations[deg]
		if val == "" {
			continue
		}
		c.decorations[deg] = val
	}
	return c, nil
}

func (c *Chord) applyEffectivePanel(nextPanel map[int]string, fallbackSkeletonId SkeletonId) {
	decomp := DecomposeIntervalPanel(nextPanel, fallbackSkeletonId)
	c.skeletonId = decomp.SkeletonId
	nextDec := TransformPanel{}
	for _, deg := range ChordDegrees {
		if val := decomp.Decorations[deg]; val != "" {
			nextDec[deg] = val
		}
	}
	c.decorations = nextDec
}

// ==================== 骨架与词典认亲属性 ====================

// SkeletonId — 当前 18 原子功能骨架 ID。
func (c *Chord) SkeletonId() SkeletonId { return c.skeletonId }

// TriadSkeletonId — 当前 6 三音/挂留根基骨架 ID。
func (c *Chord) TriadSkeletonId() TriadSkeletonId {
	return chordformula.SkeletonToTriad(c.skeletonId)
}

// IsSkeleton — 是否为不含任何装饰的纯骨架和弦。
func (c *Chord) IsSkeleton() bool { return !c.HasDecorations() }

// HasDecorations — 是否携带装饰/变音/省略。
func (c *Chord) HasDecorations() bool {
	for _, v := range c.decorations {
		if v != "" {
			return true
		}
	}
	return false
}

// IsTransformed — HasDecorations 的兼容别名。
func (c *Chord) IsTransformed() bool { return c.HasDecorations() }

// Decorations — 当前相对 skeletonId 的规范装饰面板副本。
func (c *Chord) Decorations() TransformPanel {
	cp := make(TransformPanel, len(c.decorations))
	for k, v := range c.decorations {
		if v != "" {
			cp[k] = v
		}
	}
	return cp
}

// TransformPanel — Decorations 的兼容别名。
func (c *Chord) TransformPanel() TransformPanel { return c.Decorations() }

// MatchedFormulaId — O(1) 逆查内部 97 词典命中 ID；表外自创组合返回空字符串 ""。
func (c *Chord) MatchedFormulaId() string {
	if hit := chordformula.MatchFormulaBySkeleton(c.skeletonId, c.decorations); hit != nil {
		return hit.Id
	}
	return ""
}

// BaseSymbol — 当前骨架的基础记谱符号（不受 decorations 影响）。
func (c *Chord) BaseSymbol() string {
	if meta := chordformula.LookupById(string(c.skeletonId)); meta != nil {
		return meta.ScoreDisplay
	}
	return ""
}

// BaseIntervalList — 当前骨架的基础音程列表（不受 decorations 影响）。
func (c *Chord) BaseIntervalList() []data.IntervalRef {
	if meta := chordformula.LookupById(string(c.skeletonId)); meta != nil {
		out := make([]data.IntervalRef, len(meta.IntervalList))
		copy(out, meta.IntervalList)
		return out
	}
	return nil
}

// Name — 和弦英文名（命中内部 97 词典时取词典名，否则取骨架名）。
func (c *Chord) Name() string {
	if hit := chordformula.MatchFormulaBySkeleton(c.skeletonId, c.decorations); hit != nil {
		return hit.Name
	}
	if meta := chordformula.LookupById(string(c.skeletonId)); meta != nil {
		return meta.Name
	}
	return string(c.skeletonId)
}

// CnName — 和弦中文名（命中内部 97 词典时取传统名如“大三减五”，表外组合自动合成）。
func (c *Chord) CnName() string {
	if hit := chordformula.MatchFormulaBySkeleton(c.skeletonId, c.decorations); hit != nil {
		return hit.CnName
	}
	skelCn := string(c.skeletonId)
	if meta := chordformula.LookupById(string(c.skeletonId)); meta != nil {
		skelCn = meta.CnName
	}
	return skelCn + GetScoreSymbol("", c.decorations)
}

// ScoreSymbol — 最终记谱后缀（不含根音）：命中内部 97 词典直出紧凑 ScoreDisplay，表外组合动态拼装括号后缀。
func (c *Chord) ScoreSymbol() string {
	if hit := chordformula.MatchFormulaBySkeleton(c.skeletonId, c.decorations); hit != nil {
		return hit.ScoreDisplay
	}
	return GetScoreSymbol(c.BaseSymbol(), c.decorations)
}

// GetScoreSymbol — 动态拼装表外装饰组合的乐谱后缀（镜像 TS cls_getScoreSymbol）。
func GetScoreSymbol(baseSymbol string, decorations TransformPanel) string {
	var adds []int
	var omits []int
	var sharps []string
	var flats []string
	hasDecoration := false

	for _, degree := range ChordDegrees {
		val := decorations[degree]
		if val == "" {
			continue
		}
		hasDecoration = true
		if val == "omit" {
			omits = append(omits, degree)
			continue
		}
		std := DefaultChordDegreeInterval(degree)
		switch {
		case val == std:
			adds = append(adds, degree)
		case val == "aug":
			sharps = append(sharps, "#"+strconv.Itoa(degree))
		case val == "aug+":
			sharps = append(sharps, "##"+strconv.Itoa(degree))
		case (std == "maj" && val == "min") || (std == "p" && val == "dim"):
			flats = append(flats, "b"+strconv.Itoa(degree))
		case (std == "maj" && val == "dim") || (std == "p" && val == "dim-"):
			flats = append(flats, "bb"+strconv.Itoa(degree))
		default:
			adds = append(adds, degree)
		}
	}

	if !hasDecoration {
		return baseSymbol
	}

	joinInts := func(nums []int) string {
		parts := make([]string, len(nums))
		for i, n := range nums {
			parts[i] = strconv.Itoa(n)
		}
		return strings.Join(parts, ",")
	}

	var groups []string
	if len(adds) > 0 {
		groups = append(groups, "add"+joinInts(adds))
	}
	if len(sharps) > 0 {
		groups = append(groups, strings.Join(sharps, ","))
	}
	if len(flats) > 0 {
		groups = append(groups, strings.Join(flats, ","))
	}
	if len(omits) > 0 {
		groups = append(groups, "omit"+joinInts(omits))
	}
	if len(groups) == 0 {
		return baseSymbol
	}
	return baseSymbol + "(" + strings.Join(groups, ";") + ")"
}

// ==================== 装饰、高叠延伸与剥离方法 ====================

func parseChordDegreeInput(raw any) (int, string, error) {
	switch v := raw.(type) {
	case int:
		if !validDegreeSet[v] {
			return 0, "", fmt.Errorf("Invalid chord degree: %d", v)
		}
		return v, DefaultChordDegreeInterval(v), nil
	case int8:
		d := int(v)
		if !validDegreeSet[d] {
			return 0, "", fmt.Errorf("Invalid chord degree: %d", d)
		}
		return d, DefaultChordDegreeInterval(d), nil
	case int16:
		d := int(v)
		if !validDegreeSet[d] {
			return 0, "", fmt.Errorf("Invalid chord degree: %d", d)
		}
		return d, DefaultChordDegreeInterval(d), nil
	case int32:
		d := int(v)
		if !validDegreeSet[d] {
			return 0, "", fmt.Errorf("Invalid chord degree: %d", d)
		}
		return d, DefaultChordDegreeInterval(d), nil
	case int64:
		d := int(v)
		if !validDegreeSet[d] {
			return 0, "", fmt.Errorf("Invalid chord degree: %d", d)
		}
		return d, DefaultChordDegreeInterval(d), nil
	case string:
		normalized := strings.TrimSpace(v)
		normalized = strings.ReplaceAll(normalized, "♯", "#")
		normalized = strings.ReplaceAll(normalized, "♭", "b")
		normalized = strings.ToUpper(normalized)
		normalized = strings.ReplaceAll(normalized, "B", "b")
		match := reDegree.FindStringSubmatch(normalized)
		if match == nil {
			return 0, "", fmt.Errorf("Invalid degree input: %q", v)
		}
		prefix, degreeStr, suffix := match[1], match[2], match[3]
		if prefix != "" && suffix != "" {
			return 0, "", fmt.Errorf("Invalid degree input with dual accidentals: %q", v)
		}
		degreeNum, err := strconv.Atoi(degreeStr)
		if err != nil || !validDegreeSet[degreeNum] {
			return 0, "", fmt.Errorf("Invalid degree: %s", degreeStr)
		}
		defaultType := DefaultChordDegreeInterval(degreeNum)
		hasSharp := prefix == "#" || suffix == "#"
		hasFlat := prefix == "b" || suffix == "b"
		intervalType := defaultType
		if hasSharp {
			intervalType = "aug"
		} else if hasFlat {
			if defaultType == "maj" {
				intervalType = "min"
			} else {
				intervalType = "dim"
			}
		}
		return degreeNum, intervalType, nil
	default:
		return 0, "", fmt.Errorf("Invalid chord degree input: %q", fmt.Sprint(raw))
	}
}

// Set — 变长度数写入/变音（支持 int 或 string 如 9, "#5", "b9", "2#"，顺序无关；同度冲突报错）。
func (c *Chord) Set(inputs ...any) (*Chord, error) {
	if len(inputs) == 0 {
		return c, fmt.Errorf("set() requires at least one degree input.")
	}
	seen := make(map[int]string, len(inputs))
	for _, raw := range inputs {
		deg, itv, err := parseChordDegreeInput(raw)
		if err != nil {
			return c, err
		}
		if prev, ok := seen[deg]; ok && prev != itv {
			return c, fmt.Errorf("Conflicting alterations on degree %d in a single set() call.", deg)
		}
		seen[deg] = itv
	}
	nextPanel := c.IntervalPanel()
	for deg, itv := range seen {
		nextPanel[deg] = itv
	}
	c.applyEffectivePanel(nextPanel, c.skeletonId)
	return c, nil
}

// Ext — 三度高叠延伸套餐（extension 仅允许 9 | 11 | 13；纯三音/挂留骨架调用返回 error）。
func (c *Chord) Ext(extension int) (*Chord, error) {
	if extension != 9 && extension != 11 && extension != 13 {
		return c, fmt.Errorf("ext() only accepts 9, 11, or 13 (got %d).", extension)
	}
	if IsTriadSkeletonId(string(c.skeletonId)) {
		return c, fmt.Errorf("ext(%d) requires a 6th or 7th skeleton (got %q); use set() for triad add-chords.", extension, string(c.skeletonId))
	}

	isSus2 := c.skeletonId == SkeletonDom7Sus2 || c.skeletonId == SkeletonMaj7Sus2
	isSus4 := c.skeletonId == SkeletonDom7Sus4 || c.skeletonId == SkeletonMaj7Sus4

	nextPanel := c.IntervalPanel()
	if extension >= 9 && !isSus2 && nextPanel[9] == "" {
		nextPanel[9] = "maj"
	}
	if extension >= 11 && !isSus2 && !isSus4 && nextPanel[11] == "" {
		nextPanel[11] = "p"
	}
	if extension == 13 && nextPanel[13] == "" {
		nextPanel[13] = "maj"
	}

	c.applyEffectivePanel(nextPanel, c.skeletonId)
	return c, nil
}

// SetSus — 挂留变换（susNum 仅允许 2 | 4，省略 3 度并重归约骨架）。
func (c *Chord) SetSus(susNum int) (*Chord, error) {
	if susNum != 2 && susNum != 4 {
		return c, fmt.Errorf("setSus() only accepts 2 or 4 (got %d).", susNum)
	}
	nextPanel := c.IntervalPanel()
	delete(nextPanel, 3)
	baseMap := chordformula.SkeletonDegreeMap[c.skeletonId]
	var fallback SkeletonId
	if susNum == 2 {
		if baseMap[4] != "" {
			delete(nextPanel, 4)
		}
		nextPanel[2] = "maj"
		fallback = SkeletonSus2
	} else {
		if baseMap[2] != "" {
			delete(nextPanel, 2)
		}
		nextPanel[4] = "p"
		fallback = SkeletonSus4
	}
	c.applyEffectivePanel(nextPanel, fallback)
	return c, nil
}

// SetOmit — 省略一个或多个度数（根音不可省，不支持的度数返回 error）。
func (c *Chord) SetOmit(degrees ...int) (*Chord, error) {
	if len(degrees) == 0 {
		return c, fmt.Errorf("setOmit() requires at least one degree.")
	}
	nextPanel := c.IntervalPanel()
	for _, d := range degrees {
		if !validDegreeSet[d] {
			return c, fmt.Errorf("Cannot omit unsupported degree: %d.", d)
		}
		delete(nextPanel, d)
	}
	c.applyEffectivePanel(nextPanel, c.skeletonId)
	return c, nil
}

// Unset — 卸载指定度数的装饰或取消该度数的 omit，恢复当前骨架在该度数的默认状态。
func (c *Chord) Unset(degrees ...int) (*Chord, error) {
	if len(degrees) == 0 {
		return c, fmt.Errorf("unset() requires at least one degree.")
	}
	baseMap := chordformula.SkeletonDegreeMap[c.skeletonId]
	nextPanel := c.IntervalPanel()
	for _, d := range degrees {
		if !validDegreeSet[d] {
			return c, fmt.Errorf("Cannot unset unsupported degree: %d.", d)
		}
		if baseVal, ok := baseMap[d]; ok {
			nextPanel[d] = baseVal
		} else {
			delete(nextPanel, d)
		}
	}
	c.applyEffectivePanel(nextPanel, c.skeletonId)
	return c, nil
}

// ClearDecorations — 原地清空全部 decorations 回到纯 skeletonId 状态。
func (c *Chord) ClearDecorations() *Chord {
	c.decorations = TransformPanel{}
	return c
}

// ClearTransform — ClearDecorations 的兼容别名。
func (c *Chord) ClearTransform() *Chord {
	return c.ClearDecorations()
}

// ToSkeleton — 第一阶剥离（18 功能骨架层）：返回新 *Chord 实例，不修改原实例。
func (c *Chord) ToSkeleton() *Chord {
	res, _ := New(c.RootPianoKeyId, c.skeletonId)
	return res
}

// ToTriadSkeleton — 第二阶剥离（6 三音/挂留根基层）：返回新 *Chord 实例，不修改原实例。
func (c *Chord) ToTriadSkeleton() *Chord {
	res, _ := New(c.RootPianoKeyId, SkeletonId(c.TriadSkeletonId()))
	return res
}

// ==================== 第二层：客观琴键与音程面板 ====================

// IntervalPanel — 应用 decorations 后的最终有效音程面板（度数 2..13 → 音程类型）。
func (c *Chord) IntervalPanel() map[int]string {
	panel := map[int]string{}
	baseMap := chordformula.SkeletonDegreeMap[c.skeletonId]
	for _, deg := range ChordDegrees {
		if baseType, ok := baseMap[deg]; ok {
			panel[deg] = baseType
		}
		if dec := c.decorations[deg]; dec == "omit" {
			delete(panel, deg)
		} else if dec != "" {
			panel[deg] = dec
		}
	}
	return panel
}

// IntervalList — 应用 decorations 后的升序音程列表（度数 2..13）。
func (c *Chord) IntervalList() []IntervalEntry {
	panel := c.IntervalPanel()
	entries := make([]IntervalEntry, 0, len(panel))
	for _, deg := range ChordDegrees {
		if itv := panel[deg]; itv != "" {
			entries = append(entries, IntervalEntry{Type: itv, Degree: deg})
		}
	}
	return entries
}

// PianoKeyIds — 根音开头去重保序的钢琴键列表（0..11）。
func (c *Chord) PianoKeyIds() []int {
	panel := c.IntervalPanel()
	ids := make([]int, 0, len(panel)+1)
	ids = append(ids, c.RootPianoKeyId)
	for _, deg := range ChordDegrees {
		itv := panel[deg]
		if itv == "" {
			continue
		}
		iv, err := interval.NewInterval(itv, deg)
		if err != nil {
			continue
		}
		ids = append(ids, ((c.RootPianoKeyId+iv.SemitoneGap)%12+12)%12)
	}
	return uniqInts(ids)
}

// PianoKeyIdsSorted — 升序排列的钢琴键列表（0..11）。
func (c *Chord) PianoKeyIdsSorted() []int {
	ids := append([]int(nil), c.PianoKeyIds()...)
	sort.Ints(ids)
	return ids
}

// NotesNum — 唯一钢琴键数量。
func (c *Chord) NotesNum() int {
	return len(c.PianoKeyIds())
}

// KeyMask — 12-bit 键位掩码（keymask.KeyMaskFromIds(PianoKeyIds())）。
func (c *Chord) KeyMask() uint16 {
	return keymask.KeyMaskFromIds(c.PianoKeyIds())
}

// DegreeToPianoKeyId — 有效度数（含根音 1 及 2..13）→ 钢琴键 ID（0..11）。
func (c *Chord) DegreeToPianoKeyId() map[int]int {
	panel := c.IntervalPanel()
	out := make(map[int]int, len(panel)+1)
	out[1] = c.RootPianoKeyId
	for _, deg := range ChordDegrees {
		itv := panel[deg]
		if itv == "" {
			continue
		}
		iv, err := interval.NewInterval(itv, deg)
		if err != nil {
			continue
		}
		out[deg] = ((c.RootPianoKeyId+iv.SemitoneGap)%12 + 12) % 12
	}
	return out
}

// Find — 以当前 RootPianoKeyId 为最低音向上单调递增合成 MIDI 列表后调用 FindChord，
// 确保本和弦自身读法的 BassPianoKeyId == RootPianoKeyId 且 IsRootPosition == true。
func (c *Chord) Find(cfg *FindConfig) ([]FindResult, error) {
	root := c.RootPianoKeyId
	pks := c.PianoKeyIds()
	midiList := make([]int, len(pks))
	for i, pk := range pks {
		midiList[i] = root + 48 + ((pk-root+12)%12+12)%12
	}
	return FindChord(midiList, cfg)
}

func uniqInts(values []int) []int {
	seen := make(map[int]bool, len(values))
	result := make([]int, 0, len(values))
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
