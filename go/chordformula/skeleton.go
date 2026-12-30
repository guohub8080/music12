package chordformula

import (
	"strconv"
	"strings"

	"github.com/guohub8080/music12/go/v6/data"
)

// ChordDegrees — 合法和弦音程度数（不含根音 1），升序排列。
var ChordDegrees = [9]int{2, 3, 4, 5, 6, 7, 9, 11, 13}

// TriadSkeletonId — 6 个三音/挂留根基骨架 ID（spec/04 §1.1）。
type TriadSkeletonId string

const (
	TriadMaj3 TriadSkeletonId = "maj3"
	TriadMin3 TriadSkeletonId = "min3"
	TriadDim3 TriadSkeletonId = "dim3"
	TriadAug3 TriadSkeletonId = "aug3"
	TriadSus2 TriadSkeletonId = "sus2"
	TriadSus4 TriadSkeletonId = "sus4"
)

// TriadSkeletonIds — 全部 6 个三音/挂留根基骨架（规范定义序）。
var TriadSkeletonIds = []TriadSkeletonId{
	TriadMaj3,
	TriadMin3,
	TriadDim3,
	TriadAug3,
	TriadSus2,
	TriadSus4,
}

// SkeletonId — 18 个原子功能骨架 ID（6 三音/挂留 + 2 四音六度 + 6 四音七度 + 4 挂留七度，spec/04 §1.1）。
type SkeletonId string

const (
	SkeletonMaj3     SkeletonId = "maj3"
	SkeletonMin3     SkeletonId = "min3"
	SkeletonDim3     SkeletonId = "dim3"
	SkeletonAug3     SkeletonId = "aug3"
	SkeletonSus2     SkeletonId = "sus2"
	SkeletonSus4     SkeletonId = "sus4"
	SkeletonMaj6     SkeletonId = "maj6"
	SkeletonMin6     SkeletonId = "min6"
	SkeletonMaj7     SkeletonId = "maj7"
	SkeletonDom7     SkeletonId = "dom7"
	SkeletonMin7     SkeletonId = "min7"
	SkeletonHalfDim7 SkeletonId = "halfdim7"
	SkeletonDim7     SkeletonId = "dim7"
	SkeletonMinMaj7  SkeletonId = "minmaj7"
	SkeletonDom7Sus2 SkeletonId = "dom7sus2"
	SkeletonDom7Sus4 SkeletonId = "dom7sus4"
	SkeletonMaj7Sus2 SkeletonId = "maj7sus2"
	SkeletonMaj7Sus4 SkeletonId = "maj7sus4"
)

// SkeletonIds — 全部 18 个原子功能骨架（规范定义序）。
var SkeletonIds = []SkeletonId{
	SkeletonMaj3,
	SkeletonMin3,
	SkeletonDim3,
	SkeletonAug3,
	SkeletonSus2,
	SkeletonSus4,
	SkeletonMaj6,
	SkeletonMin6,
	SkeletonMaj7,
	SkeletonDom7,
	SkeletonMin7,
	SkeletonHalfDim7,
	SkeletonDim7,
	SkeletonMinMaj7,
	SkeletonDom7Sus2,
	SkeletonDom7Sus4,
	SkeletonMaj7Sus2,
	SkeletonMaj7Sus4,
}

// SkeletonToTriadMap — 18 功能骨架 → 6 三音/挂留根基投影映射。
var SkeletonToTriadMap = map[SkeletonId]TriadSkeletonId{
	SkeletonMaj3:     TriadMaj3,
	SkeletonMin3:     TriadMin3,
	SkeletonDim3:     TriadDim3,
	SkeletonAug3:     TriadAug3,
	SkeletonSus2:     TriadSus2,
	SkeletonSus4:     TriadSus4,
	SkeletonMaj6:     TriadMaj3,
	SkeletonMin6:     TriadMin3,
	SkeletonMaj7:     TriadMaj3,
	SkeletonDom7:     TriadMaj3,
	SkeletonMin7:     TriadMin3,
	SkeletonHalfDim7: TriadDim3,
	SkeletonDim7:     TriadDim3,
	SkeletonMinMaj7:  TriadMin3,
	SkeletonDom7Sus2: TriadSus2,
	SkeletonDom7Sus4: TriadSus4,
	SkeletonMaj7Sus2: TriadSus2,
	SkeletonMaj7Sus4: TriadSus4,
}

// SkeletonDegreeMap — 18 骨架各自的固有度数 → 音程类型映射。
var SkeletonDegreeMap = map[SkeletonId]map[int]string{
	SkeletonMaj3:     {3: "maj", 5: "p"},
	SkeletonMin3:     {3: "min", 5: "p"},
	SkeletonDim3:     {3: "min", 5: "dim"},
	SkeletonAug3:     {3: "maj", 5: "aug"},
	SkeletonSus2:     {2: "maj", 5: "p"},
	SkeletonSus4:     {4: "p", 5: "p"},
	SkeletonMaj6:     {3: "maj", 5: "p", 6: "maj"},
	SkeletonMin6:     {3: "min", 5: "p", 6: "maj"},
	SkeletonMaj7:     {3: "maj", 5: "p", 7: "maj"},
	SkeletonDom7:     {3: "maj", 5: "p", 7: "min"},
	SkeletonMin7:     {3: "min", 5: "p", 7: "min"},
	SkeletonHalfDim7: {3: "min", 5: "dim", 7: "min"},
	SkeletonDim7:     {3: "min", 5: "dim", 7: "dim"},
	SkeletonMinMaj7:  {3: "min", 5: "p", 7: "maj"},
	SkeletonDom7Sus2: {2: "maj", 5: "p", 7: "min"},
	SkeletonDom7Sus4: {4: "p", 5: "p", 7: "min"},
	SkeletonMaj7Sus2: {2: "maj", 5: "p", 7: "maj"},
	SkeletonMaj7Sus4: {4: "p", 5: "p", 7: "maj"},
}

var (
	skeletonIdSet        = map[string]bool{}
	triadSkeletonIdSet   = map[string]bool{}
	formulaByIdMap       = map[string]*data.ChordFormulaData{}
	formulaBySkeletonKey = map[string]*data.ChordFormulaData{}
)

func init() {
	for _, id := range SkeletonIds {
		skeletonIdSet[string(id)] = true
	}
	for _, id := range TriadSkeletonIds {
		triadSkeletonIdSet[string(id)] = true
	}
	for i := range data.ChordFormulas {
		f := &data.ChordFormulas[i]
		formulaByIdMap[f.Id] = f
		key := SerializeSkeletonDecorationKey(SkeletonId(f.SkeletonId), f.Decorations)
		formulaBySkeletonKey[key] = f
	}
}

// IsSkeletonId — 判断字符串是否为 18 个原子功能骨架 ID 之一。
func IsSkeletonId(id string) bool {
	return skeletonIdSet[id]
}

// IsTriadSkeletonId — 判断字符串是否为 6 个三音/挂留根基骨架 ID 之一。
func IsTriadSkeletonId(id string) bool {
	return triadSkeletonIdSet[id]
}

// SkeletonToTriad — 返回 18 骨架对应的 6 三音/挂留根基骨架 ID。
func SkeletonToTriad(id SkeletonId) TriadSkeletonId {
	return SkeletonToTriadMap[id]
}

// SkeletonDecomposition — 规范态骨架分解结果（spec/04 §1.2）。
type SkeletonDecomposition struct {
	SkeletonId      SkeletonId
	TriadSkeletonId TriadSkeletonId
	IsSkeleton      bool
	Decorations     map[int]string
}

// DecomposeIntervalPanel — 将任意有效音程面板（度数 2..13 → 音程类型）唯一分解为
// 规范 (SkeletonId, TriadSkeletonId, IsSkeleton, Decorations)。
// 当核心三度/挂留音被显式省略（如 omit3）时保留 fallbackSkeletonId（空值默认 SkeletonMaj3）。
func DecomposeIntervalPanel(panel map[int]string, fallbackSkeletonId SkeletonId) SkeletonDecomposition {
	if fallbackSkeletonId == "" || !IsSkeletonId(string(fallbackSkeletonId)) {
		fallbackSkeletonId = SkeletonMaj3
	}
	d2 := panel[2]
	d3 := panel[3]
	d4 := panel[4]
	d5 := panel[5]
	d6 := panel[6]
	d7 := panel[7]

	fallbackTriad := SkeletonToTriadMap[fallbackSkeletonId]
	core := ""

	switch {
	case d3 == "maj":
		core = "maj"
	case d3 == "min":
		core = "min"
	case d3 == "" && d2 == "maj" && d4 == "p":
		if fallbackTriad == TriadSus4 {
			core = "sus4"
		} else {
			core = "sus2"
		}
	case d3 == "" && d2 == "maj":
		core = "sus2"
	case d3 == "" && d4 == "p":
		core = "sus4"
	}

	skeletonId := fallbackSkeletonId

	switch core {
	case "maj":
		switch {
		case d7 == "maj":
			skeletonId = SkeletonMaj7
		case d7 == "min":
			skeletonId = SkeletonDom7
		case d7 == "" && d6 == "maj" && (d5 == "p" || (d5 == "" && fallbackSkeletonId == SkeletonMaj6)):
			skeletonId = SkeletonMaj6
		case d7 == "" && d5 == "aug":
			skeletonId = SkeletonAug3
		default:
			skeletonId = SkeletonMaj3
		}
	case "min":
		switch {
		case d7 == "maj":
			skeletonId = SkeletonMinMaj7
		case d7 == "min":
			if d5 == "dim" {
				skeletonId = SkeletonHalfDim7
			} else {
				skeletonId = SkeletonMin7
			}
		case d7 == "dim":
			if d5 == "dim" {
				skeletonId = SkeletonDim7
			} else {
				skeletonId = SkeletonMin3
			}
		case d7 == "" && d6 == "maj" && (d5 == "p" || (d5 == "" && fallbackSkeletonId == SkeletonMin6)):
			skeletonId = SkeletonMin6
		case d7 == "" && d5 == "dim":
			skeletonId = SkeletonDim3
		default:
			skeletonId = SkeletonMin3
		}
	case "sus2":
		switch d7 {
		case "maj":
			skeletonId = SkeletonMaj7Sus2
		case "min":
			skeletonId = SkeletonDom7Sus2
		default:
			skeletonId = SkeletonSus2
		}
	case "sus4":
		switch d7 {
		case "maj":
			skeletonId = SkeletonMaj7Sus4
		case "min":
			skeletonId = SkeletonDom7Sus4
		default:
			skeletonId = SkeletonSus4
		}
	}

	baseMap := SkeletonDegreeMap[skeletonId]
	decorations := map[int]string{}
	hasAnyDecoration := false

	for _, deg := range ChordDegrees {
		baseVal, hasBase := baseMap[deg]
		curVal := panel[deg]
		if hasBase {
			if curVal == "" {
				decorations[deg] = "omit"
				hasAnyDecoration = true
			} else if curVal != baseVal {
				decorations[deg] = curVal
				hasAnyDecoration = true
			}
		} else if curVal != "" {
			decorations[deg] = curVal
			hasAnyDecoration = true
		}
	}

	return SkeletonDecomposition{
		SkeletonId:      skeletonId,
		TriadSkeletonId: SkeletonToTriadMap[skeletonId],
		IsSkeleton:      !hasAnyDecoration,
		Decorations:     decorations,
	}
}

// DeriveSkeleton — 从音程列表推导规范骨架与装饰分解。
func DeriveSkeleton(intervalList []data.IntervalRef) SkeletonDecomposition {
	panel := make(map[int]string, len(intervalList))
	for _, ref := range intervalList {
		if ref.Type != "" && ref.Num > 0 {
			panel[ref.Num] = ref.Type
		}
	}
	return DecomposeIntervalPanel(panel, SkeletonMaj3)
}

// SerializeSkeletonDecorationKey — 生成 (skeletonId, decorations) 唯一确定性哈希键。
func SerializeSkeletonDecorationKey(skeletonId SkeletonId, decorations map[int]string) string {
	var parts []string
	for _, deg := range ChordDegrees {
		if val := decorations[deg]; val != "" {
			parts = append(parts, strconv.Itoa(deg)+":"+val)
		}
	}
	return string(skeletonId) + "|" + strings.Join(parts, ",")
}

// MatchFormulaBySkeleton — O(1) 用 (skeletonId, decorations) 逆查内部 97 词典；未命中返回 nil。
func MatchFormulaBySkeleton(skeletonId SkeletonId, decorations map[int]string) *data.ChordFormulaData {
	return formulaBySkeletonKey[SerializeSkeletonDecorationKey(skeletonId, decorations)]
}

// LookupById — O(1) 查找内部 97 词典元数据，不存在返回 nil。
func LookupById(chordFormulaId string) *data.ChordFormulaData {
	return formulaByIdMap[chordFormulaId]
}
