// findByScaleHash — 键集 → 全部调式读法，与 typescript Find/findByScaleHash 对齐。
// 惰性 Scale getter 待 scale 模块移植后补充（本包先返回读法数据层）。
package find

import (
	"github.com/guohub8080/music12/go/v5/data"
	"github.com/guohub8080/music12/go/v5/keymask"
)

// ScaleHashOptions — scaleModeIds / excludeAsRoot 过滤
type ScaleHashOptions struct {
	ScaleModeIds  []string // 命中 scaleModeId 或 aliasModeIds 任一
	ExcludeAsRoot *int     // 排除以该 pianoKeyId 为根音的读法
}

// ScaleHashReading — 单条调式读法
type ScaleHashReading struct {
	Entry     data.ScaleHashEntry
	ScaleName string // 根音符号·中文名
}

// FindByScaleHash — pianoKeyIds → 调式读法列表
func FindByScaleHash(pianoKeyIds []int, opts *ScaleHashOptions) []ScaleHashReading {
	uniq := keymask.SortedUniqueIds(pianoKeyIds)
	entries := scaleHashMap[keymask.KeyMaskFromIds(uniq)]
	out := []ScaleHashReading{}
	for _, entry := range entries {
		if opts != nil && len(opts.ScaleModeIds) > 0 {
			hit := false
			for _, want := range opts.ScaleModeIds {
				if entry.ScaleModeId == want {
					hit = true
					break
				}
				for _, alias := range entry.AliasModeIds {
					if alias == want {
						hit = true
						break
					}
				}
			}
			if !hit {
				continue
			}
		}
		if opts != nil && opts.ExcludeAsRoot != nil && entry.RootPianoKeyId == *opts.ExcludeAsRoot {
			continue
		}
		out = append(out, ScaleHashReading{Entry: entry, ScaleName: entry.RootPianoKeySymbol + "·" + entry.CnName})
	}
	return out
}
