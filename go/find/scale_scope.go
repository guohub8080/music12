package find

import (
	"fmt"
	"sort"

	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/keymask"
	"github.com/guohub8080/music12/go/v6/pianokey"
	"github.com/guohub8080/music12/go/v6/scalemode"
)

// ScaleScope — 全库统一 7 档音阶冷热范围预设（spec/06 §5.1）。
type ScaleScope string

const (
	ScopeMajor      ScaleScope = "major"
	ScopeMinor      ScaleScope = "minor"
	ScopeMajorMinor ScaleScope = "majorMinor"
	ScopeDiatonic   ScaleScope = "diatonic"
	ScopeWestern    ScaleScope = "western"
	ScopePentatonic ScaleScope = "pentatonic"
	ScopeAll        ScaleScope = "all"
)

var (
	majorModes      = []string{"NATURAL_MAJOR"}
	minorModes      = []string{"NATURAL_MINOR"}
	majorMinorModes = []string{"NATURAL_MAJOR", "NATURAL_MINOR"}
	diatonicRest    = []string{"DORIAN", "PHRYGIAN", "LYDIAN", "MIXOLYDIAN", "LOCRIAN"}
	westernRest     = []string{"HARMONIC_MAJOR", "HARMONIC_MINOR", "MELODIC_MINOR_ASCENDING", "MELODIC_MAJOR_DESCENDING"}
	pentatonicModes = []string{"GONG", "SHANG", "JUE", "ZHI", "YU"}

	scaleScopeModeMap = map[ScaleScope][]string{}
	hotFirstModeOrder []string
	scalePool         []scalePoolEntry
	scaleHashMap      = map[uint16][]data.ScaleHashEntry{}
)

type scalePoolEntry struct {
	rootPianoKeyId     int
	rootPianoKeySymbol string
	scaleModeId        string
	meta               *data.ScaleModeData
	profiles           []*data.ScaleProfileData
	keyMask            uint16
	pianoKeyIds        []int
	pianoKeyIdsSorted  []int
	degreeToPianoKeyId [7]int  // -1 = 缺度
	pianoKeyIdToDegree [12]int // 0 = 非调内
	pianoKeyIdToAlter  [12]int
}

func init() {
	diatonicModes := append(append([]string{}, majorMinorModes...), diatonicRest...)
	westernModes := append(append([]string{}, diatonicModes...), westernRest...)

	hotHead := map[string]bool{}
	for _, m := range westernModes {
		hotHead[m] = true
	}
	for _, m := range pentatonicModes {
		hotHead[m] = true
	}

	var longTail []string
	for i := range data.ScaleModes {
		id := data.ScaleModes[i].Id
		if !hotHead[id] {
			longTail = append(longTail, id)
		}
	}

	// 高频前置 45 结构排列：[0..2 majorMinor] [2..7 diatonic rest] [7..11 western rest] [11..16 pentatonic] [16..45 long tail]
	hotFirstModeOrder = make([]string, 0, len(data.ScaleModes))
	hotFirstModeOrder = append(hotFirstModeOrder, majorMinorModes...)
	hotFirstModeOrder = append(hotFirstModeOrder, diatonicRest...)
	hotFirstModeOrder = append(hotFirstModeOrder, westernRest...)
	hotFirstModeOrder = append(hotFirstModeOrder, pentatonicModes...)
	hotFirstModeOrder = append(hotFirstModeOrder, longTail...)

	scaleScopeModeMap = map[ScaleScope][]string{
		ScopeMajor:      majorModes,
		ScopeMinor:      minorModes,
		ScopeMajorMinor: majorMinorModes,
		ScopeDiatonic:   diatonicModes,
		ScopeWestern:    westernModes,
		ScopePentatonic: pentatonicModes,
		ScopeAll:        hotFirstModeOrder,
	}

	scalePool = make([]scalePoolEntry, 0, len(hotFirstModeOrder)*12)
	for _, modeId := range hotFirstModeOrder {
		meta, err := scalemode.MetaById(modeId)
		if err != nil {
			continue
		}
		profiles, _ := scalemode.GetScaleProfiles(modeId)
		for root := 0; root < 12; root++ {
			mask := keymask.Rotate(meta.BaseKeyMask, root)
			pks := make([]int, 0, meta.NotesNum)
			var d2pk [7]int
			for i := range d2pk {
				d2pk[i] = -1
			}
			var pk2d [12]int
			var pk2a [12]int

			for d := 1; d <= 7; d++ {
				semi := meta.DegreeSemitones[d-1]
				if semi < 0 {
					continue
				}
				pk := (root + semi) % 12
				pks = append(pks, pk)
				d2pk[d-1] = pk
				pk2d[pk] = d
				pk2a[pk] = meta.DegreeAlterations[d-1]
			}
			sortedPks := append([]int(nil), pks...)
			sort.Ints(sortedPks)

			scalePool = append(scalePool, scalePoolEntry{
				rootPianoKeyId:     root,
				rootPianoKeySymbol: pianokey.Symbols[root],
				scaleModeId:        modeId,
				meta:               meta,
				profiles:           profiles,
				keyMask:            mask,
				pianoKeyIds:        pks,
				pianoKeyIdsSorted:  sortedPks,
				degreeToPianoKeyId: d2pk,
				pianoKeyIdToDegree: pk2d,
				pianoKeyIdToAlter:  pk2a,
			})
		}
	}

	for _, b := range data.ScaleHash {
		scaleHashMap[b.Mask] = b.Entries
	}
}

type resolvedScaleFilter struct {
	allowedModes          map[string]bool // nil = 全放行（由 contiguousSlice 控制）
	profileOverrideByMode map[string]string
	useContiguous         bool
	sliceStart            int
	sliceEnd              int
}

func resolveScaleFilter(scope ScaleScope, scopes []ScaleScope, scaleModeIds []string, hasScaleModeIds bool, defaultScope ScaleScope) (resolvedScaleFilter, error) {
	overrides := map[string]string{}

	if hasScaleModeIds {
		allowed := make(map[string]bool, len(scaleModeIds))
		for _, rawId := range scaleModeIds {
			canonical, err := scalemode.ResolveScaleModeId(rawId)
			if err != nil {
				return resolvedScaleFilter{}, fmt.Errorf("Unknown scaleModeId or profileId: %q.", rawId)
			}
			activeProfile, err := scalemode.ResolveScaleProfileId(rawId)
			if err != nil {
				return resolvedScaleFilter{}, fmt.Errorf("Unknown scaleModeId or profileId: %q.", rawId)
			}
			allowed[canonical] = true
			if _, exists := overrides[canonical]; !exists {
				overrides[canonical] = activeProfile
			}
		}
		return resolvedScaleFilter{
			allowedModes:          allowed,
			profileOverrideByMode: overrides,
		}, nil
	}

	var scopeList []ScaleScope
	if scopes != nil {
		scopeList = scopes
	} else if scope != "" {
		scopeList = []ScaleScope{scope}
	} else {
		scopeList = []ScaleScope{defaultScope}
	}

	if len(scopeList) == 0 {
		return resolvedScaleFilter{
			allowedModes:          map[string]bool{},
			profileOverrideByMode: overrides,
			useContiguous:         true,
			sliceStart:            0,
			sliceEnd:              0,
		}, nil
	}

	if len(scopeList) == 1 {
		sc := scopeList[0]
		if _, ok := scaleScopeModeMap[sc]; !ok {
			return resolvedScaleFilter{}, fmt.Errorf("Unknown scale scope: %q.", string(sc))
		}
		start, end := 0, len(scalePool)
		switch sc {
		case ScopeMajor:
			start, end = 0, 12
		case ScopeMinor:
			start, end = 12, 24
		case ScopeMajorMinor:
			start, end = 0, 24
		case ScopeDiatonic:
			start, end = 0, 84
		case ScopeWestern:
			start, end = 0, 132
		case ScopePentatonic:
			start, end = 132, 192
		case ScopeAll:
			start, end = 0, len(scalePool)
		}
		return resolvedScaleFilter{
			allowedModes:          nil,
			profileOverrideByMode: overrides,
			useContiguous:         true,
			sliceStart:            start,
			sliceEnd:              end,
		}, nil
	}

	allowed := map[string]bool{}
	for _, sc := range scopeList {
		modeList, ok := scaleScopeModeMap[sc]
		if !ok {
			return resolvedScaleFilter{}, fmt.Errorf("Unknown scale scope: %q.", string(sc))
		}
		for _, m := range modeList {
			allowed[m] = true
		}
	}
	return resolvedScaleFilter{
		allowedModes:          allowed,
		profileOverrideByMode: overrides,
	}, nil
}

func scopeAllowsMode(sc ScaleScope, modeId string) bool {
	if sc == "" || sc == ScopeAll {
		return true
	}
	for _, m := range scaleScopeModeMap[sc] {
		if m == modeId {
			return true
		}
	}
	return false
}
