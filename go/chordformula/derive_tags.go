package chordformula

import (
	"sort"

	"github.com/guohub8080/music12/go/v6/data"
)

// ==================== 标签推导（镜像 deriveTags.ts，204 行语义全量） ====================

// 标签五维度：家族 / sus 扩展级 / 性质 / 变音 / 结构。
// 全部从 intervalList 客观推导，无需手填（已用全部 97 公式验证：0 遗漏、0 歧义）。

// stackOrder — 三度堆叠链顺序。
var stackOrder = []int{1, 3, 5, 7, 9, 11, 13}

// nonGeneStandard — 非基因度数的标准音程（变音检测基准）。
var nonGeneStandard = map[int]string{5: "p", 9: "maj", 11: "p", 13: "maj"}

// DeriveTags — 从音程列表自动推导和弦的全部标签。
// 入参 intervalList 形如 [{"maj",3},{"p",5},{"min",7}]；根音度数 1 自动并入。
func DeriveTags(intervalList []data.IntervalRef) []string {
	has := func(set map[int]bool, d int) bool { return set[d] }
	_ = has

	degrees := map[int]bool{1: true}
	intervalMap := map[int]string{}
	for _, intervalRef := range intervalList {
		degrees[intervalRef.Num] = true
		intervalMap[intervalRef.Num] = intervalRef.Type
	}

	familyTags := deriveFamilyTags(degrees)
	isSus := len(familyTags) > 0 && familyTags[0] == "sus"

	tags := append([]string{}, familyTags...)
	if isSus {
		tags = append(tags, deriveExtensionTag(degrees))
	}
	tags = append(tags, deriveQualityTags(intervalMap, degrees)...)
	tags = append(tags, deriveAlterationTags(intervalMap)...)
	tags = append(tags, deriveStructureTags(degrees)...)
	return tags
}

// deriveFamilyTags — 几和弦：无三度但有 2/4 → sus；否则按堆叠链连续性取最高级。
func deriveFamilyTags(degrees map[int]bool) []string {
	has3, has2, has4 := degrees[3], degrees[2], degrees[4]
	if !has3 && (has2 || has4) {
		return []string{"sus"}
	}
	family := 3
	for stackIndex := 2; stackIndex < len(stackOrder); stackIndex++ {
		prev, cur := degrees[stackOrder[stackIndex-1]], degrees[stackOrder[stackIndex]]
		if prev && cur && (stackOrder[stackIndex] == 7 || stackOrder[stackIndex] == 9 || stackOrder[stackIndex] == 11 || stackOrder[stackIndex] == 13) {
			family = stackOrder[stackIndex]
		} else if prev && !cur {
			break // 链断了
		}
	}
	return []string{"chord" + itoa(family)}
}

// deriveExtensionTag — sus 家族扩展级别（最高度数）。
func deriveExtensionTag(degrees map[int]bool) string {
	for _, degree := range []int{13, 11, 9, 7, 5, 3} {
		if degrees[degree] {
			return "ext" + itoa(degree)
		}
	}
	return "ext5"
}

// deriveQualityTags — 性质标签（3度+5度+7度 音程组合）。
func deriveQualityTags(intervalMap map[int]string, degrees map[int]bool) []string {
	d3, d5, d7 := intervalMap[3], intervalMap[5], intervalMap[7]

	// sus 无三度：性质由七度决定
	if !degrees[3] {
		tags := []string{}
		if d7 == "maj" {
			tags = append(tags, "maj7")
		} else if d7 == "min" {
			tags = append(tags, "dom")
		}
		return tags
	}

	// 增三和弦（大三 + 增五，无七度）
	if d3 == "maj" && d5 == "aug" && d7 == "" {
		return []string{"aug"}
	}

	// 减系（小三 + 减五）
	if d3 == "min" && d5 == "dim" {
		switch d7 {
		case "dim":
			return []string{"dim"}
		case "min":
			return []string{"halfdim"}
		case "maj":
			return []string{"min", "maj7"}
		}
		return []string{"dim"} // 减三（无七度）
	}

	// 有七度：3度+7度组合
	if d7 == "maj" && d3 == "min" {
		return []string{"min", "maj7"}
	}
	if d7 == "maj" {
		return []string{"maj7"}
	}
	if d7 == "min" && d3 == "min" {
		return []string{"min"}
	}
	if d7 == "min" {
		return []string{"dom"}
	}

	// 无七度三和弦
	if d3 == "min" {
		return []string{"min"}
	}
	if d3 == "maj" {
		return []string{"maj"}
	}
	return []string{}
}

// deriveAlterationTags — 变音标签（偏离纯五/大九/纯十一/大十三）。
func deriveAlterationTags(intervalMap map[int]string) []string {
	tags := []string{}
	// Object.entries 数值升序迭代 → 5,9,11,13
	degs := make([]int, 0, len(nonGeneStandard))
	for degree := range nonGeneStandard {
		degs = append(degs, degree)
	}
	sort.Ints(degs)
	hasAltered := false
	for _, degree := range degs {
		actual := intervalMap[degree]
		if actual == "" || actual == nonGeneStandard[degree] {
			continue
		}
		if !hasAltered {
			tags = append(tags, "altered")
			hasAltered = true
		}
		direction := "flat"
		if actual == "aug" || actual == "aug+" {
			direction = "sharp"
		}
		tags = append(tags, direction+itoa(degree))
	}
	return tags
}

// deriveStructureTags — 结构标签：含 6 度 → add6；高音无 7 度或含三度附加 2/4 度 → add。
func deriveStructureTags(degrees map[int]bool) []string {
	tags := []string{}
	if degrees[6] {
		tags = append(tags, "add6")
	}
	hasUpperWithout7 := (degrees[9] || degrees[11] || degrees[13]) && !degrees[7]
	hasTriadAdded2Or4 := degrees[3] && (degrees[2] || degrees[4])
	if hasUpperWithout7 || hasTriadAdded2Or4 {
		tags = append(tags, "add")
	}
	return tags
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [8]byte{}
	stackIndex := len(buf)
	for n > 0 {
		stackIndex--
		buf[stackIndex] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		stackIndex--
		buf[stackIndex] = '-'
	}
	return string(buf[stackIndex:])
}
