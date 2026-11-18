package main

// cmd_chord.go —— chord 域：create / find / transform / formulas
import (
	"fmt"
	"strings"

	chord "github.com/guohub8080/music12/go/v5/chord"
	chordformula "github.com/guohub8080/music12/go/v5/chordformula"
	find "github.com/guohub8080/music12/go/v5/find"
	interval "github.com/guohub8080/music12/go/v5/interval"
)

func dispatchChord(verb string, args []string) error {
	switch verb {
	case "create":
		return runChordCreate(args)
	case "find":
		return runChordFind(args)
	case "transform":
		return runChordTransform(args)
	case "formulas":
		return runChordFormulas(args)
	default:
		return fmt.Errorf("未知 chord 动词 %q（可用: create find transform formulas）", verb)
	}
}

func runChordCreate(args []string) error {
	flags := newFlagSet("chord create")
	rootPianoKeyId := flags.Int("root", 0, "根音 pianoKeyId (0-11)")
	formulaId := flags.String("formula", "maj3", "和弦公式 ID（如 dom7）")
	sets := flags.String("set", "", "变换串，逗号分隔（如 \"#5,b9\"）")
	omitDegree := flags.Int("omit", 0, "省略音度数（0=不省略）")
	susDegree := flags.Int("sus", 0, "挂留度数（0=不挂留）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：chord create 0 dom7（根音 + 公式）
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, formulaId); err != nil {
		return err
	}
	builtChord, err := chord.NewChord(*rootPianoKeyId, *formulaId)
	if err != nil {
		return err
	}
	if *sets != "" {
		for _, one := range strings.Split(*sets, ",") {
			transformed, transformErr := builtChord.Set(strings.TrimSpace(one))
			if transformErr != nil {
				return transformErr
			}
			builtChord = transformed
		}
	}
	if *omitDegree != 0 {
		builtChord = builtChord.SetOmit(*omitDegree)
	}
	if *susDegree != 0 {
		builtChord = builtChord.SetSus(*susDegree)
	}
	return writeJSON(chordToMap(builtChord))
}

// chordToMap —— Chord 实例的完整序列化（create / transform 共用）。
func chordToMap(builtChord *chord.Chord) map[string]any {
	pianoKeyIds, err := builtChord.PianoKeyIds()
	if err != nil {
		pianoKeyIds = []int{}
	}
	sortedPianoKeyIds, sortErr := builtChord.PianoKeyIdsSorted()
	if sortErr != nil {
		sortedPianoKeyIds = []int{}
	}
	notesNum, notesNumErr := builtChord.NotesNum()
	if notesNumErr != nil {
		notesNum = 0
	}
	return map[string]any{
		"chordFormulaId":    builtChord.ChordFormulaId(),
		"rootPianoKeyId":    builtChord.RootPianoKeyId,
		"name":              builtChord.Name(),
		"cnName":            builtChord.CnName(),
		"scoreSymbol":       builtChord.ScoreSymbol(),
		"baseSymbol":        builtChord.BaseSymbol(),
		"pianoKeyIds":       pianoKeyIds,
		"pianoKeyIdsSorted": sortedPianoKeyIds,
		"semitonesList":     builtChord.SemitonesList(),
		"notesNum":          notesNum,
		"intervalList":      builtChord.IntervalList(),
		"intervalPanel":     builtChord.IntervalPanel(),
		"isTransformed":     builtChord.IsTransformed(),
	}
}

func runChordFind(args []string) error {
	flags := newFlagSet("chord find")
	midiRaw := flags.String("midi", "", "MIDI 音高列表，逗号分隔（如 60,64,67）")
	isStrict := flags.Bool("strict", false, "只留完全匹配")
	rootLocation := flags.Int("root-location", -1, "指定根音 pianoKeyId；-1 = 不限")
	fallback := flags.String("fallback", "", "降级策略（空 | pcset）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：chord find 60,64,67,69（或顶层 find 60,64,67）
	if err := positionalList(flags, 0, midiRaw); err != nil {
		return err
	}
	midiList, err := parseIntList(*midiRaw)
	if err != nil {
		return err
	}
	config := &find.FindConfig{IsStrict: *isStrict, Fallback: *fallback}
	if *rootLocation >= 0 {
		specifiedRoot := *rootLocation
		config.RootNoteLocation = &specifiedRoot
	}
	findings, err := find.FindChord(midiList, config)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"input":    midiList,
		"readings": findReadings(findings),
	})
}

func runChordTransform(args []string) error {
	flags := newFlagSet("chord transform")
	rootPianoKeyId := flags.Int("root", 0, "原和弦根音 pianoKeyId")
	formulaId := flags.String("formula", "maj3", "原和弦公式 ID")
	givenRaw := flags.String("keys", "", "实际按下的键位列表，逗号分隔（如 0,4,10）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：chord transform 0 dom7 0,4,10,14
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, formulaId); err != nil {
		return err
	}
	if err := positionalList(flags, 2, givenRaw); err != nil {
		return err
	}
	givenPianoKeyIds, err := parseIntList(*givenRaw)
	if err != nil {
		return err
	}
	originChord, err := chord.NewChord(*rootPianoKeyId, *formulaId)
	if err != nil {
		return err
	}
	// 由 IntervalPanel（度→类型）推出 NotesPanel（度→pianoKeyId）。
	intervalPanel := originChord.IntervalPanel()
	notesPanel := make(map[int]int, len(intervalPanel))
	for degree, intervalType := range intervalPanel {
		degreeInterval, intervalErr := interval.NewInterval(intervalType, degree)
		if intervalErr != nil {
			return intervalErr
		}
		notesPanel[degree] = (*rootPianoKeyId + degreeInterval.SemitoneGap) % 12
	}
	transformResult := chord.GetChordTransformByPianoKeyIds(
		chord.OriginChordInfo{RootNotePianoKeyId: *rootPianoKeyId, NotesPanel: notesPanel},
		givenPianoKeyIds,
	)
	return writeJSON(map[string]any{
		"origin":           chordToMap(originChord),
		"givenPianoKeyIds": givenPianoKeyIds,
		"transform":        transformResult,
	})
}

func runChordFormulas(args []string) error {
	flags := newFlagSet("chord formulas")
	tagsRaw := flags.String("tags", "", "标签过滤，逗号分隔（如 dom,altered）")
	formulaId := flags.String("id", "", "精确查询单个公式 ID")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：chord formulas sus（标签列表）
	if err := positionalList(flags, 0, tagsRaw); err != nil {
		return err
	}
	if *formulaId != "" {
		formulaMeta, err := chordformula.MetaById(*formulaId)
		if err != nil {
			return err
		}
		return writeJSON(formulaMeta)
	}
	metas := chordformula.AllMetaList()
	if *tagsRaw != "" {
		metas = chordformula.ByTags(parseTagList(*tagsRaw))
	}
	return writeJSON(map[string]any{
		"count":    len(metas),
		"formulas": metas,
	})
}
