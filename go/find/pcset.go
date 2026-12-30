package find

import "github.com/guohub8080/music12/go/v6/chord"

// FindPcset — 集合论 prime form 身份 + 最近邻标准和弦（基于 97 公式 BaseKeyMask 位旋转构建轻量内存池，零 NearestChords 表）。
func FindPcset(ids []int) *PcsetResult {
	return chord.FindPcset(ids)
}
