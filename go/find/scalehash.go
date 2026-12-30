package find

import (
	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/keymask"
	"github.com/guohub8080/music12/go/v6/scale"
	"github.com/guohub8080/music12/go/v6/scalemode"
)

// ScaleHashOptions — FindByScaleHash 过滤选项（支持 7 档 Scope / Scopes 并集 / ScaleModeIds / ExcludeAsRoot）。
type ScaleHashOptions struct {
	Scope         ScaleScope
	Scopes        []ScaleScope
	ScaleModeIds  []string
	ExcludeAsRoot *int
}

// ScaleHashReading — 运行时 O(1) 组装的调式哈希查询结果（含惰性 Scale() 与 Spellings()，spec/06 §5.2–§5.3）。
type ScaleHashReading struct {
	Entry              data.ScaleHashEntry
	RootPianoKeyId     int
	RootPianoKeySymbol string
	ScaleModeId        string
	ActiveProfileId    string
	CnName             string
	TonicQuality       string
	Forte              string
	Tags               []string
	ProfileIds         []string
	Profiles           []*data.ScaleProfileData
	PianoKeyIds        []int
	PianoKeyIdToDegree map[int]*int
	DegreeAlterations  [7]*int
	ScaleName          string

	scaleCached bool
	scaleVal    *scale.Scale
}

// Scale — 惰性构造并缓存的第二层 *scale.Scale 实例（按 ActiveProfileId 构造）。
func (r *ScaleHashReading) Scale() (*scale.Scale, error) {
	if r.scaleCached {
		return r.scaleVal, nil
	}
	s, err := scale.New(r.RootPianoKeyId, r.ActiveProfileId)
	if err != nil {
		return nil, err
	}
	r.scaleVal = s
	r.scaleCached = true
	return s, nil
}

// Spellings — 惰性委托第三层 Scale.GetSpellings()（与 spec/05 §4.2 共用 ScaleSpelling）。
func (r *ScaleHashReading) Spellings() ([]scale.ScaleSpelling, error) {
	s, err := r.Scale()
	if err != nil {
		return nil, err
	}
	return s.GetSpellings(), nil
}

// FindByScaleHash — 完整键集 → 全部客观调式结构读法（126 键集 O(1) 查表 + 第三层惰性拼写，spec/06 §5）。
func FindByScaleHash(pianoKeyIds []int, opts *ScaleHashOptions) ([]ScaleHashReading, error) {
	var scope ScaleScope
	var scopes []ScaleScope
	var modeIds []string
	var hasModeIds bool
	var excludeAsRoot *int
	if opts != nil {
		scope = opts.Scope
		scopes = opts.Scopes
		if opts.ScaleModeIds != nil {
			modeIds = opts.ScaleModeIds
			hasModeIds = true
		}
		excludeAsRoot = opts.ExcludeAsRoot
	}

	filter, err := resolveScaleFilter(scope, scopes, modeIds, hasModeIds, ScopeAll)
	if err != nil {
		return nil, err
	}

	uniq := keymask.SortedUniqueIds(pianoKeyIds)
	entries := scaleHashMap[keymask.KeyMaskFromIds(uniq)]
	if len(entries) == 0 {
		return []ScaleHashReading{}, nil
	}

	out := make([]ScaleHashReading, 0, len(entries))
	for _, entry := range entries {
		if excludeAsRoot != nil && entry.RootPianoKeyId == *excludeAsRoot {
			continue
		}
		if filter.allowedModes != nil && !filter.allowedModes[entry.ScaleModeId] {
			continue
		}
		if filter.useContiguous && !hasModeIds {
			if scopes != nil && len(scopes) == 0 {
				continue
			}
			singleScope := scope
			if len(scopes) == 1 {
				singleScope = scopes[0]
			}
			if singleScope != "" && !scopeAllowsMode(singleScope, entry.ScaleModeId) {
				continue
			}
		}

		meta, metaErr := scalemode.MetaById(entry.ScaleModeId)
		if metaErr != nil {
			continue
		}
		profiles, _ := scalemode.GetScaleProfiles(entry.ScaleModeId)
		activeProfileId := entry.ScaleModeId
		if ov, ok := filter.profileOverrideByMode[entry.ScaleModeId]; ok {
			activeProfileId = ov
		}
		cnName := meta.CnName
		if p, pErr := scalemode.GetScaleProfileById(activeProfileId); pErr == nil {
			cnName = p.CnName
		}

		pks := make([]int, len(meta.Semitones))
		for i, semi := range meta.Semitones {
			pks[i] = (entry.RootPianoKeyId + semi) % 12
		}
		pk2d := make(map[int]*int, 12)
		for pk := 0; pk < 12; pk++ {
			pk2d[pk] = nil
		}
		var degAlts [7]*int
		for d := 1; d <= 7; d++ {
			semi := meta.DegreeSemitones[d-1]
			if semi < 0 {
				degAlts[d-1] = nil
				continue
			}
			degCopy := d
			pk2d[(entry.RootPianoKeyId+semi)%12] = &degCopy
			altCopy := meta.DegreeAlterations[d-1]
			degAlts[d-1] = &altCopy
		}

		out = append(out, ScaleHashReading{
			Entry:              entry,
			RootPianoKeyId:     entry.RootPianoKeyId,
			RootPianoKeySymbol: entry.RootPianoKeySymbol,
			ScaleModeId:        entry.ScaleModeId,
			ActiveProfileId:    activeProfileId,
			CnName:             cnName,
			TonicQuality:       meta.TonicQuality,
			Forte:              meta.Forte,
			Tags:               meta.Tags,
			ProfileIds:         meta.ProfileIds,
			Profiles:           profiles,
			PianoKeyIds:        pks,
			PianoKeyIdToDegree: pk2d,
			DegreeAlterations:  degAlts,
			ScaleName:          entry.RootPianoKeySymbol + "·" + cnName,
		})
	}
	return out, nil
}
