package find

import (
	"fmt"

	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/scale"
	"github.com/guohub8080/music12/go/v6/scalemode"
)

// FindNotesInScalesOptions — FindNotesInScales 选项（spec/06 §6.3）。
type FindNotesInScalesOptions struct {
	Scope          ScaleScope   // 单档预设（默认 ScopeMajorMinor）
	Scopes         []ScaleScope // 多档预设并集（非 nil 时优先于 Scope）
	ScaleModeIds   []string     // 精确限定 45 结构 ID / 63 档案 ID / 别名（非 nil 时优先于 Scope/Scopes）
	ExcludeRoots   []any        // 显式排除主音
	IncludeOwnRoot bool         // 单音输入时是否保留以该音自身为主音的调式（默认 false）
	Limit          *int         // 可选最大返回条数上限
}

// NoteInScaleMatch — 单个音在命中调式中的级数、变音与半音角色。
type NoteInScaleMatch struct {
	PianoKeyId     int    `json:"pianoKeyId"`
	PianoKeySymbol string `json:"pianoKeySymbol"`
	Semitones      int    `json:"semitones"`
	Degree         int    `json:"degree"`
	Alter          int    `json:"alter"`
}

// NotesInScaleResult — FindNotesInScales 单条命中结果（spec/06 §6.3）。
type NotesInScaleResult struct {
	RootPianoKeyId     int                      `json:"rootPianoKeyId"`
	RootPianoKeySymbol string                   `json:"rootPianoKeySymbol"`
	ScaleModeId        string                   `json:"scaleModeId"`
	ActiveProfileId    string                   `json:"activeProfileId"`
	CnName             string                   `json:"cnName"`
	ScaleName          string                   `json:"scaleName"`
	ProfileIds         []string                 `json:"profileIds"`
	Profiles           []*data.ScaleProfileData `json:"profiles"`
	PianoKeyIds        []int                    `json:"pianoKeyIds"`
	MatchedNotes       []NoteInScaleMatch       `json:"matchedNotes"`

	scaleCached bool
	scaleVal    *scale.Scale
}

// Scale — 惰性构造并缓存的第二层 *scale.Scale 实例（按 ActiveProfileId 构造）。
func (r *NotesInScaleResult) Scale() (*scale.Scale, error) {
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

// FindNotesInScales — 反查单个或多个音落在哪些调式中及各自充当第几级（7 档冷热 Scope + 540 条轻量位掩码池，spec/06 §6.3）。
func FindNotesInScales(notes any, opts *FindNotesInScalesOptions) ([]NotesInScaleResult, error) {
	normalizedIds, inputMask, err := normalizePianoKeyInputs(notes)
	if err != nil {
		return nil, err
	}

	var excludeRoots []any
	var includeOwnRoot bool
	var limit *int
	var scope ScaleScope
	var scopes []ScaleScope
	var modeIds []string
	var hasModeIds bool

	if opts != nil {
		excludeRoots = opts.ExcludeRoots
		includeOwnRoot = opts.IncludeOwnRoot
		limit = opts.Limit
		scope = opts.Scope
		scopes = opts.Scopes
		if opts.ScaleModeIds != nil {
			modeIds = opts.ScaleModeIds
			hasModeIds = true
		}
	}

	excludedRoots, err := buildExcludedRootSet(normalizedIds, excludeRoots, includeOwnRoot)
	if err != nil {
		return nil, err
	}

	if limit != nil {
		if *limit < 0 {
			return nil, fmt.Errorf("limit must be a non-negative integer.")
		}
		if *limit == 0 {
			return []NotesInScaleResult{}, nil
		}
	}

	filter, err := resolveScaleFilter(scope, scopes, modeIds, hasModeIds, ScopeMajorMinor)
	if err != nil {
		return nil, err
	}

	start, end := 0, len(scalePool)
	if filter.useContiguous {
		start, end = filter.sliceStart, filter.sliceEnd
	}

	results := []NotesInScaleResult{}
	for i := start; i < end; i++ {
		entry := &scalePool[i]
		if filter.allowedModes != nil && !filter.allowedModes[entry.scaleModeId] {
			continue
		}
		if excludedRoots[entry.rootPianoKeyId] {
			continue
		}
		if (entry.keyMask & inputMask) != inputMask {
			continue
		}

		activeProfileId := entry.scaleModeId
		if ov, ok := filter.profileOverrideByMode[entry.scaleModeId]; ok {
			activeProfileId = ov
		}
		cnName := entry.meta.CnName
		if p, pErr := scalemode.GetScaleProfileById(activeProfileId); pErr == nil {
			cnName = p.CnName
		}

		matched := make([]NoteInScaleMatch, len(normalizedIds))
		for idx, pk := range normalizedIds {
			matched[idx] = NoteInScaleMatch{
				PianoKeyId:     pk,
				PianoKeySymbol: pianoKeySymbolOf(pk),
				Semitones:      (pk - entry.rootPianoKeyId + 12) % 12,
				Degree:         entry.pianoKeyIdToDegree[pk],
				Alter:          entry.pianoKeyIdToAlter[pk],
			}
		}

		pksCopy := make([]int, len(entry.pianoKeyIds))
		copy(pksCopy, entry.pianoKeyIds)

		results = append(results, NotesInScaleResult{
			RootPianoKeyId:     entry.rootPianoKeyId,
			RootPianoKeySymbol: entry.rootPianoKeySymbol,
			ScaleModeId:        entry.scaleModeId,
			ActiveProfileId:    activeProfileId,
			CnName:             cnName,
			ScaleName:          entry.rootPianoKeySymbol + "·" + cnName,
			ProfileIds:         entry.meta.ProfileIds,
			Profiles:           entry.profiles,
			PianoKeyIds:        pksCopy,
			MatchedNotes:       matched,
		})

		if limit != nil && len(results) >= *limit {
			break
		}
	}
	return results, nil
}

// DegreePositionConstraint — 度数位置约束（复音程 8–14 自动归一）。
type DegreePositionConstraint struct {
	PianoKeyId int `json:"pianoKeyId"`
	As         int `json:"as"`
}

// FindScaleByDegreePositionsOptions — FindScaleByDegreePositions 可选范围过滤（默认 ScopeAll）。
type FindScaleByDegreePositionsOptions struct {
	Scope        ScaleScope
	Scopes       []ScaleScope
	ScaleModeIds []string
}

// ScaleData — FindScaleByDegreePositions 返回项（v6.0 正名 RootPianoKeyId + ProfileIds，spec/06 §6.4）。
type ScaleData struct {
	RootPianoKeyId    int      `json:"rootPianoKeyId"`
	ScaleModeId       string   `json:"scaleModeId"`
	ProfileIds        []string `json:"profileIds"`
	PianoKeyIds       []int    `json:"pianoKeyIds"`
	PianoKeyIdsSorted []int    `json:"pianoKeyIdsSorted"`
}

func normalizeDegree(degree int) int {
	if degree == 0 || degree == 1 {
		return 1
	}
	if degree >= 8 && degree <= 14 {
		return degree - 7
	}
	return degree
}

// FindScaleByDegreePositions — 根据度数位置约束查找调式（复用 540 条轻量索引池，支持 7 档 Scope，spec/06 §6.4）。
func FindScaleByDegreePositions(constraints []DegreePositionConstraint, opts ...*FindScaleByDegreePositionsOptions) ([]ScaleData, error) {
	if len(constraints) == 0 {
		return []ScaleData{}, nil
	}

	var scope ScaleScope
	var scopes []ScaleScope
	var modeIds []string
	var hasModeIds bool
	if len(opts) > 0 && opts[0] != nil {
		scope = opts[0].Scope
		scopes = opts[0].Scopes
		if opts[0].ScaleModeIds != nil {
			modeIds = opts[0].ScaleModeIds
			hasModeIds = true
		}
	}

	filter, err := resolveScaleFilter(scope, scopes, modeIds, hasModeIds, ScopeAll)
	if err != nil {
		return nil, err
	}

	constraintMap := map[int]int{}
	for _, c := range constraints {
		d := normalizeDegree(c.As)
		if d >= 1 && d <= 7 {
			constraintMap[d] = c.PianoKeyId
		}
	}
	if len(constraintMap) == 0 {
		return []ScaleData{}, nil
	}

	start, end := 0, len(scalePool)
	if filter.useContiguous {
		start, end = filter.sliceStart, filter.sliceEnd
	}

	out := []ScaleData{}
	for i := start; i < end; i++ {
		entry := &scalePool[i]
		if filter.allowedModes != nil && !filter.allowedModes[entry.scaleModeId] {
			continue
		}
		match := true
		for d, expected := range constraintMap {
			if entry.degreeToPianoKeyId[d-1] != expected {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		pks := make([]int, len(entry.pianoKeyIds))
		copy(pks, entry.pianoKeyIds)
		sortedPks := make([]int, len(entry.pianoKeyIdsSorted))
		copy(sortedPks, entry.pianoKeyIdsSorted)
		out = append(out, ScaleData{
			RootPianoKeyId:    entry.rootPianoKeyId,
			ScaleModeId:       entry.scaleModeId,
			ProfileIds:        entry.meta.ProfileIds,
			PianoKeyIds:       pks,
			PianoKeyIdsSorted: sortedPks,
		})
	}
	return out, nil
}
