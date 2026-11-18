package chord

import "sort"

// ==================== 变换推导（镜像 getChordTransformByLocationList.ts） ====================

// OriginChordInfo — 原始和弦信息：根音 + 音符面板（度数 → 钢琴键 ID；缺度不进 map）。
// TS 侧 notesPanel 是 Record<度数, Note|null>；移植收窄为度数→键，等价且免循环引用。
type OriginChordInfo struct {
	RootNotePianoKeyId int
	NotesPanel         map[int]int
}

// TransformResult — 变换结果六桶（全部返回，空桶为空切片，与 TS 恒返回六键对齐）。
type TransformResult struct {
	Omit []int
	Min  []int
	Maj  []int
	P    []int
	Dim  []int
	Aug  []int
}

// 半音数 → 桶名（新增音的音程类型）
var semitoneToBucket = map[int]string{
	1: "min", 2: "maj", 3: "min", 4: "maj", 5: "p", 6: "aug",
	7: "p", 8: "min", 9: "maj", 10: "min", 11: "maj",
}

// 半音数 → 度数
var semitoneToDegree = map[int]int{
	1: 2, 2: 2, 3: 3, 4: 3, 5: 4, 6: 4,
	7: 5, 8: 6, 9: 6, 10: 7, 11: 7,
}

// GetChordTransformByPianoKeyIds — 比较原始和弦音符与给定键位，推导变换（omit/add/alter）。
// 语义：origin∩given=common；origin 有 given 无 → omit（按度数升序）；
// given 有 origin 无 → 按根音上半音间隔入 min/maj/p/dim/aug 桶（保持 given 顺序）。
func GetChordTransformByPianoKeyIds(origin OriginChordInfo, givenPianoKeyIds []int) TransformResult {
	result := TransformResult{Omit: []int{}, Min: []int{}, Maj: []int{}, P: []int{}, Dim: []int{}, Aug: []int{}}

	// 原始有效键位 + 度数升序（TS 对象整型键迭代即升序）
	degrees := make([]int, 0, len(origin.NotesPanel))
	originKeyIds := make([]int, 0, len(origin.NotesPanel))
	degreeOf := map[int]int{} // 键 → 度（同键多度时后者覆盖，与 toPairs 顺序一致）
	for degree := range origin.NotesPanel {
		degrees = append(degrees, degree)
	}
	sort.Ints(degrees)
	for _, degree := range degrees {
		pianoKeyId := origin.NotesPanel[degree]
		originKeyIds = append(originKeyIds, pianoKeyId)
		degreeOf[pianoKeyId] = degree
	}

	// common = origin ∩ given（以 origin 侧判定）
	inGiven := map[int]bool{}
	for _, givenPianoKeyId := range givenPianoKeyIds {
		inGiven[givenPianoKeyId] = true
	}
	for _, degree := range degrees {
		pianoKeyId := origin.NotesPanel[degree]
		if !inGiven[pianoKeyId] {
			result.Omit = append(result.Omit, degree)
		}
	}

	// given 有 origin 无 → 半音间隔入桶
	inOrigin := map[int]bool{}
	for _, pianoKeyId := range originKeyIds {
		inOrigin[pianoKeyId] = true
	}
	push := func(bucket string, degree int) {
		switch bucket {
		case "min":
			result.Min = append(result.Min, degree)
		case "maj":
			result.Maj = append(result.Maj, degree)
		case "p":
			result.P = append(result.P, degree)
		case "dim":
			result.Dim = append(result.Dim, degree)
		case "aug":
			result.Aug = append(result.Aug, degree)
		}
	}
	for _, givenPianoKeyId := range givenPianoKeyIds {
		if inOrigin[givenPianoKeyId] {
			continue
		}
		gap := getUpwardGap(origin.RootNotePianoKeyId, givenPianoKeyId)
		bucket, hasBucket := semitoneToBucket[gap]
		degree, hasDegree := semitoneToDegree[gap]
		if hasBucket && hasDegree {
			push(bucket, degree)
		}
	}

	return result
}

// getUpwardGap — 根音向上半音间隔（负数 +12，镜像 getUpwardPianoKeyGap）。
func getUpwardGap(base, target int) int {
	gap := target - base
	if gap < 0 {
		gap += 12
	}
	return gap
}
