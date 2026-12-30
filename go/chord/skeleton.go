package chord

import (
	"github.com/guohub8080/music12/go/v6/chordformula"
	"github.com/guohub8080/music12/go/v6/data"
)

// Re-export Layer-1 18 SkeletonId & 6 TriadSkeletonId types, constants and pure helpers
// so consumers of package chord have direct, zero-import-friction access.
type (
	SkeletonId            = chordformula.SkeletonId
	TriadSkeletonId       = chordformula.TriadSkeletonId
	SkeletonDecomposition = chordformula.SkeletonDecomposition
)

const (
	TriadMaj3 = chordformula.TriadMaj3
	TriadMin3 = chordformula.TriadMin3
	TriadDim3 = chordformula.TriadDim3
	TriadAug3 = chordformula.TriadAug3
	TriadSus2 = chordformula.TriadSus2
	TriadSus4 = chordformula.TriadSus4
)

const (
	SkeletonMaj3     = chordformula.SkeletonMaj3
	SkeletonMin3     = chordformula.SkeletonMin3
	SkeletonDim3     = chordformula.SkeletonDim3
	SkeletonAug3     = chordformula.SkeletonAug3
	SkeletonSus2     = chordformula.SkeletonSus2
	SkeletonSus4     = chordformula.SkeletonSus4
	SkeletonMaj6     = chordformula.SkeletonMaj6
	SkeletonMin6     = chordformula.SkeletonMin6
	SkeletonMaj7     = chordformula.SkeletonMaj7
	SkeletonDom7     = chordformula.SkeletonDom7
	SkeletonMin7     = chordformula.SkeletonMin7
	SkeletonHalfDim7 = chordformula.SkeletonHalfDim7
	SkeletonDim7     = chordformula.SkeletonDim7
	SkeletonMinMaj7  = chordformula.SkeletonMinMaj7
	SkeletonDom7Sus2 = chordformula.SkeletonDom7Sus2
	SkeletonDom7Sus4 = chordformula.SkeletonDom7Sus4
	SkeletonMaj7Sus2 = chordformula.SkeletonMaj7Sus2
	SkeletonMaj7Sus4 = chordformula.SkeletonMaj7Sus4
)

var (
	ChordDegrees     = chordformula.ChordDegrees
	SkeletonIds      = chordformula.SkeletonIds
	TriadSkeletonIds = chordformula.TriadSkeletonIds
)

// IsSkeletonId — 判断字符串是否为 18 个原子功能骨架 ID 之一。
func IsSkeletonId(id string) bool { return chordformula.IsSkeletonId(id) }

// IsTriadSkeletonId — 判断字符串是否为 6 个三音/挂留根基骨架 ID 之一。
func IsTriadSkeletonId(id string) bool { return chordformula.IsTriadSkeletonId(id) }

// DecomposeIntervalPanel — 将有效音程面板唯一分解为规范 (SkeletonId, Decorations)。
func DecomposeIntervalPanel(panel map[int]string, fallbackSkeletonId SkeletonId) SkeletonDecomposition {
	return chordformula.DecomposeIntervalPanel(panel, fallbackSkeletonId)
}

// DeriveSkeleton — 从音程列表推导规范骨架与装饰分解。
func DeriveSkeleton(intervalList []data.IntervalRef) SkeletonDecomposition {
	return chordformula.DeriveSkeleton(intervalList)
}
