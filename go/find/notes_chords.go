package find

import (
	"fmt"

	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/chordformula"
	"github.com/guohub8080/music12/go/v6/data"
	"github.com/guohub8080/music12/go/v6/keymask"
)

// ChordNotesScope — FindNotesInChords 候选池范围（spec/06 §6.2）。
type ChordNotesScope string

const (
	ChordScopeSkeletons ChordNotesScope = "skeletons"
	ChordScopeAll       ChordNotesScope = "all"
)

// FindNotesInChordsOptions — FindNotesInChords 选项。
type FindNotesInChordsOptions struct {
	Scope          ChordNotesScope // 默认 "skeletons"（18 骨架 + power5 = 228）
	FormulaIds     []string        // 非 nil 时优先于 Scope（含 "power5"；未知 ID 返回 error）
	ExcludeRoots   []any           // 支持 pianoKeyId (0..11) 或单字母符号
	IncludeOwnRoot bool            // 单音输入时是否保留以该音自身为根音的和弦（默认 false）
}

// NoteInChordMatch — 单个音在命中和弦中的度数与半音角色。
type NoteInChordMatch struct {
	PianoKeyId     int    `json:"pianoKeyId"`
	PianoKeySymbol string `json:"pianoKeySymbol"`
	Semitones      int    `json:"semitones"`
	IntervalType   string `json:"intervalType"`
	IntervalNum    int    `json:"intervalNum"`
}

// NotesInChordResult — FindNotesInChords 单条命中结果（天然兼容 FormatChordSymbol 等输出层）。
type NotesInChordResult struct {
	RootPianoKeyId     int                    `json:"rootPianoKeyId"`
	RootPianoKeySymbol string                 `json:"rootPianoKeySymbol"`
	FormulaId          string                 `json:"formulaId"`
	SkeletonId         *chord.SkeletonId      `json:"skeletonId"`
	TriadSkeletonId    *chord.TriadSkeletonId `json:"triadSkeletonId"`
	ChordName          string                 `json:"chordName"`
	PianoKeyIds        []int                  `json:"pianoKeyIds"`
	MatchedNotes       []NoteInChordMatch     `json:"matchedNotes"`

	chordCached bool
	chordVal    *chord.Chord
}

// Chord — 惰性构造并缓存的 *chord.Chord 实例（power5 返回 nil, nil）。
func (r *NotesInChordResult) Chord() (*chord.Chord, error) {
	if r.chordCached {
		return r.chordVal, nil
	}
	if r.FormulaId == "power5" {
		r.chordCached = true
		return nil, nil
	}
	c, err := chord.UnpackFormulaToChord(r.RootPianoKeyId, r.FormulaId)
	if err != nil {
		return nil, err
	}
	r.chordVal = c
	r.chordCached = true
	return c, nil
}

type pkIntervalRole struct {
	intervalType string
	intervalNum  int
	valid        bool
}

type chordNotesPoolEntry struct {
	rootPianoKeyId     int
	rootPianoKeySymbol string
	formulaId          string
	skeletonId         *chord.SkeletonId
	triadSkeletonId    *chord.TriadSkeletonId
	chordName          string
	keyMask            uint16
	pianoKeyIds        []int
	pkToInterval       [12]pkIntervalRole
}

var (
	chordPoolByFormula = map[string][]chordNotesPoolEntry{}
	chordSkeletonPool  []chordNotesPoolEntry
	chordAll97Pool     []chordNotesPoolEntry
)

func buildChordNotesPoolForTemplate(
	formulaId string,
	skeletonId *chord.SkeletonId,
	triadSkeletonId *chord.TriadSkeletonId,
	baseKeyMask uint16,
	intervalList []data.IntervalRef,
	semitonesList []int,
) []chordNotesPoolEntry {
	entries := make([]chordNotesPoolEntry, 0, 12)
	for root := 0; root < 12; root++ {
		mask := keymask.Rotate(baseKeyMask, root)
		var pkToItv [12]pkIntervalRole
		pkToItv[root] = pkIntervalRole{intervalType: "p", intervalNum: 1, valid: true}
		pks := []int{root}
		seenPk := [12]bool{}
		seenPk[root] = true

		for i := 0; i < len(intervalList) && i < len(semitonesList); i++ {
			pk := (root + semitonesList[i]) % 12
			if !seenPk[pk] {
				seenPk[pk] = true
				pks = append(pks, pk)
			}
			if !pkToItv[pk].valid {
				pkToItv[pk] = pkIntervalRole{
					intervalType: intervalList[i].Type,
					intervalNum:  intervalList[i].Num,
					valid:        true,
				}
			}
		}

		rootSym := pianoKeySymbolOf(root)
		entries = append(entries, chordNotesPoolEntry{
			rootPianoKeyId:     root,
			rootPianoKeySymbol: rootSym,
			formulaId:          formulaId,
			skeletonId:         skeletonId,
			triadSkeletonId:    triadSkeletonId,
			chordName:          rootSym + formulaId,
			keyMask:            mask,
			pianoKeyIds:        pks,
			pkToInterval:       pkToItv,
		})
	}
	return entries
}

func init() {
	chordAll97Pool = make([]chordNotesPoolEntry, 0, len(data.ChordFormulas)*12)
	for i := range data.ChordFormulas {
		meta := &data.ChordFormulas[i]
		sk := chord.SkeletonId(meta.SkeletonId)
		tr := chord.TriadSkeletonId(meta.TriadSkeletonId)
		entries := buildChordNotesPoolForTemplate(
			meta.Id, &sk, &tr, meta.BaseKeyMask, meta.IntervalList, meta.SemitonesList,
		)
		chordPoolByFormula[meta.Id] = entries
		chordAll97Pool = append(chordAll97Pool, entries...)
	}

	power5Entries := buildChordNotesPoolForTemplate(
		"power5",
		nil,
		nil,
		(1<<0)|(1<<7),
		[]data.IntervalRef{{Type: "p", Num: 5}},
		[]int{7},
	)
	chordPoolByFormula["power5"] = power5Entries

	chordSkeletonPool = make([]chordNotesPoolEntry, 0, (len(chordformula.SkeletonIds)+1)*12)
	for _, sk := range chordformula.SkeletonIds {
		chordSkeletonPool = append(chordSkeletonPool, chordPoolByFormula[string(sk)]...)
	}
	chordSkeletonPool = append(chordSkeletonPool, power5Entries...)
}

// FindNotesInChords — 反查单个或多个音落在哪些和弦中及各自充当几度音（spec/06 §6.2）。
// notes 支持单个 int(0..11)/string(单字母位置符号) 或 []int / []string / []any。
func FindNotesInChords(notes any, opts *FindNotesInChordsOptions) ([]NotesInChordResult, error) {
	normalizedIds, inputMask, err := normalizePianoKeyInputs(notes)
	if err != nil {
		return nil, err
	}

	var excludeRoots []any
	var includeOwnRoot bool
	if opts != nil {
		excludeRoots = opts.ExcludeRoots
		includeOwnRoot = opts.IncludeOwnRoot
	}
	excludedRoots, err := buildExcludedRootSet(normalizedIds, excludeRoots, includeOwnRoot)
	if err != nil {
		return nil, err
	}

	var candidates []chordNotesPoolEntry
	if opts != nil && opts.FormulaIds != nil {
		seenFids := map[string]bool{}
		for _, fid := range opts.FormulaIds {
			if seenFids[fid] {
				continue
			}
			seenFids[fid] = true
			pool, ok := chordPoolByFormula[fid]
			if !ok {
				return nil, fmt.Errorf("Unknown chord formulaId: %q.", fid)
			}
			candidates = append(candidates, pool...)
		}
	} else {
		scope := ChordScopeSkeletons
		if opts != nil && opts.Scope != "" {
			scope = opts.Scope
		}
		switch scope {
		case ChordScopeSkeletons:
			candidates = chordSkeletonPool
		case ChordScopeAll:
			candidates = chordAll97Pool
		default:
			return nil, fmt.Errorf("Invalid scope for findNotesInChords: %q (expected \"skeletons\" or \"all\").", string(scope))
		}
	}

	results := []NotesInChordResult{}
	for _, entry := range candidates {
		if excludedRoots[entry.rootPianoKeyId] {
			continue
		}
		if (entry.keyMask & inputMask) != inputMask {
			continue
		}

		matched := make([]NoteInChordMatch, len(normalizedIds))
		for i, pk := range normalizedIds {
			info := entry.pkToInterval[pk]
			matched[i] = NoteInChordMatch{
				PianoKeyId:     pk,
				PianoKeySymbol: pianoKeySymbolOf(pk),
				Semitones:      (pk - entry.rootPianoKeyId + 12) % 12,
				IntervalType:   info.intervalType,
				IntervalNum:    info.intervalNum,
			}
		}

		pksCopy := make([]int, len(entry.pianoKeyIds))
		copy(pksCopy, entry.pianoKeyIds)

		var skCopy *chord.SkeletonId
		if entry.skeletonId != nil {
			v := *entry.skeletonId
			skCopy = &v
		}
		var trCopy *chord.TriadSkeletonId
		if entry.triadSkeletonId != nil {
			v := *entry.triadSkeletonId
			trCopy = &v
		}

		results = append(results, NotesInChordResult{
			RootPianoKeyId:     entry.rootPianoKeyId,
			RootPianoKeySymbol: entry.rootPianoKeySymbol,
			FormulaId:          entry.formulaId,
			SkeletonId:         skCopy,
			TriadSkeletonId:    trCopy,
			ChordName:          entry.chordName,
			PianoKeyIds:        pksCopy,
			MatchedNotes:       matched,
		})
	}
	return results, nil
}
