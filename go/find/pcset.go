// findPcset — 集合论降级读法（fallback:"pcset" 时才触发），与 typescript findPcset 对齐。
package find

import (
	"strconv"
	"strings"

	"github.com/guohub8080/music12/go/v5/data"
	"github.com/guohub8080/music12/go/v5/keymask"
	"github.com/guohub8080/music12/go/v5/pianokey"
)

// NearestInfo — 最近邻实例（97 公式 × 12 根音中的等距并列者）
type NearestInfo struct {
	FormulaId       string
	Root            int
	TransformString string
	MaskDistance    int
}

// PcsetResult — 集合论身份
type PcsetResult struct {
	Type              string
	Level             int
	PrimeFormIds      []int
	Forte             string
	CnName            string
	Name              string
	Description       string
	Tags              []string
	PianoKeyIdsSorted []int
	IsRootPosition    bool
	NearestDistance   int
	Nearests          []NearestInfo
}

func keyOf(ids []int) string {
	parts := make([]string, len(ids))
	for valueIndex, value := range ids {
		parts[valueIndex] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}

// describeNearest — 实例相对输入的差量描述：needRoot / omitN / extraS（空 = 完全一致）
func describeNearest(inst data.NearestChordData, inputIds []int) string {
	inSet := map[int]bool{}
	for _, pianoKeyId := range inputIds {
		inSet[pianoKeyId] = true
	}
	instSet := map[int]bool{}
	for _, pianoKeyId := range inst.SortedIds {
		instSet[pianoKeyId] = true
	}
	omitted := []int{}
	needRoot := false
	for _, pianoKeyId := range inst.SortedIds {
		if inSet[pianoKeyId] {
			continue
		}
		degree := inst.PkToDegree[pianoKeyId]
		if degree == 1 {
			needRoot = true
		} else {
			omitted = append(omitted, degree)
		}
	}
	extras := []string{}
	for _, pianoKeyId := range inputIds {
		if !instSet[pianoKeyId] {
			extras = append(extras, pianokey.Symbols[pianoKeyId])
		}
	}
	parts := []string{}
	if needRoot {
		parts = append(parts, "needRoot")
	}
	if len(omitted) > 0 {
		degreeStrings := make([]string, len(omitted))
		for degreeIndex, degree := range omitted {
			degreeStrings[degreeIndex] = strconv.Itoa(degree)
		}
		parts = append(parts, "omit"+strings.Join(degreeStrings, ","))
	}
	if len(extras) > 0 {
		parts = append(parts, "extra"+strings.Join(extras, ","))
	}
	description := strings.Join(parts, " ")
	if description == "" {
		return "(完全一致)"
	}
	return description
}

// FindPcset — prime form 命名 + 最近邻和弦实例
func FindPcset(ids []int) *PcsetResult {
	sorted := keymask.SortedUniqueIds(ids)
	inputMask := keymask.KeyMaskFromIds(sorted)
	pfIds := keymask.IdsFromKeyMask(keymask.PrimeFormMask(inputMask))
	result := &PcsetResult{
		Type:              "pcset",
		Level:             3,
		PrimeFormIds:      pfIds,
		PianoKeyIdsSorted: sorted,
		IsRootPosition:    false,
		NearestDistance:   1 << 30,
	}
	if named, ok := data.PcsetNameTable[keyOf(pfIds)]; ok {
		result.Forte, result.CnName, result.Name, result.Description, result.Tags = named.Forte, named.CnName, named.Name, named.Description, named.Tags
	}
	for _, inst := range data.NearestChords {
		degree := keymask.MaskDistance(inputMask, keymask.KeyMaskFromIds(inst.SortedIds))
		if degree < result.NearestDistance {
			result.NearestDistance = degree
			result.Nearests = nil
		}
		if degree == result.NearestDistance {
			result.Nearests = append(result.Nearests, NearestInfo{
				FormulaId:       inst.FormulaId,
				Root:            inst.Root,
				TransformString: describeNearest(inst, sorted),
				MaskDistance:    degree,
			})
		}
	}
	if result.NearestDistance > 4 {
		result.Nearests = nil
	}
	return result
}
