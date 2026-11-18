package main

// cmd_scale.go —— scale 域：create / degree-chord / all-chords / find / notes-in /
// notes-in-all / degree-of / degree-in-all / by-degrees / note-by-degree /
// root-note / alter-sum / mode-info / modes
import (
	"fmt"
	"strconv"
	"strings"

	find "github.com/guohub8080/music12/go/v5/find"
	note "github.com/guohub8080/music12/go/v5/note"
	scale "github.com/guohub8080/music12/go/v5/scale"
	scalemode "github.com/guohub8080/music12/go/v5/scalemode"
)

func dispatchScale(verb string, args []string) error {
	switch verb {
	case "create":
		return runScaleCreate(args)
	case "degree-chord":
		return runScaleDegreeChord(args)
	case "all-chords":
		return runScaleAllChords(args)
	case "find":
		return runScaleFind(args)
	case "notes-in":
		return runScaleNotesIn(args)
	case "notes-in-all":
		return runScaleNotesInAll(args)
	case "degree-of":
		return runScaleDegreeOf(args)
	case "degree-in-all":
		return runScaleDegreeInAll(args)
	case "by-degrees":
		return runScaleByDegrees(args)
	case "note-by-degree":
		return runScaleNoteByDegree(args)
	case "root-note":
		return runScaleRootNote(args)
	case "alter-sum":
		return runScaleAlterSum(args)
	case "mode-info":
		return runScaleModeInfo(args)
	case "modes":
		return runScaleModes(args)
	default:
		return fmt.Errorf("未知 scale 动词 %q", verb)
	}
}

// scaleToMap —— Scale 实例的完整序列化。
func scaleToMap(builtScale *scale.Scale) map[string]any {
	degreeToPianoKeyId := make([]int, 0, 7)
	degreeAlterations := make([]int, 0, 7)
	for degree := 1; degree <= 7; degree++ {
		degreeToPianoKeyId = append(degreeToPianoKeyId, builtScale.DegreeToPianoKeyIdAt(degree))
		degreeAlterations = append(degreeAlterations, builtScale.DegreeAlterationsAt(degree))
	}
	return map[string]any{
		"rootPianoKeyId":     builtScale.RootPianoKeyId(),
		"scaleModeId":        builtScale.ScaleModeId(),
		"modeName":           builtScale.ModeName(),
		"type":               builtScale.Type(),
		"pianoKeyIds":        builtScale.PianoKeyIds(),
		"pianoKeyIdsSorted":  builtScale.PianoKeyIdsSorted(),
		"degreeToPianoKeyId": degreeToPianoKeyId,
		"degreeAlterations":  degreeAlterations,
		"description":        builtScale.SimpleDescription(),
		"naturalNotesNum":    builtScale.NaturalNotesNum(),
		"alteredNotesNum":    builtScale.AlteredNotesNum(),
	}
}

func runScaleCreate(args []string) error {
	flags := newFlagSet("scale create")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId (0-11)")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式 ID（如 DORIAN）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：主音 + 调式
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	builtScale, err := scale.NewScale(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	return writeJSON(scaleToMap(builtScale))
}

func runScaleDegreeChord(args []string) error {
	flags := newFlagSet("scale degree-chord")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式 ID")
	degree := flags.Int("degree", 1, "级数（1-7）")
	seventh := flags.Bool("seventh", false, "用七和弦（默认三和弦）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：主音 + 调式 + 级数（如 scale degree-chord 0 NATURAL_MAJOR 5）
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	if err := positionalInt(flags, 2, degree); err != nil {
		return err
	}
	builtScale, err := scale.NewScale(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	var findings []find.FindResult
	if *seventh {
		findings, err = builtScale.GetScaleDegreeChord7(*degree)
	} else {
		findings, err = builtScale.GetScaleDegreeChord3(*degree)
	}
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"scale":    scaleToMap(builtScale),
		"degree":   *degree,
		"seventh":  *seventh,
		"readings": findReadings(findings),
	})
}

func runScaleAllChords(args []string) error {
	flags := newFlagSet("scale all-chords")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式 ID")
	seventh := flags.Bool("seventh", false, "用七和弦（默认三和弦）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：主音 + 调式
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	builtScale, err := scale.NewScale(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	degrees := make([]map[string]any, 0, 7)
	for degree := 1; degree <= 7; degree++ {
		var findings []find.FindResult
		var chordErr error
		if *seventh {
			findings, chordErr = builtScale.GetScaleDegreeChord7(degree)
		} else {
			findings, chordErr = builtScale.GetScaleDegreeChord3(degree)
		}
		if chordErr != nil {
			degrees = append(degrees, map[string]any{"degree": degree, "error": chordErr.Error()})
			continue
		}
		chordNames := make([]string, 0, len(findings))
		for _, finding := range findings {
			chordNames = append(chordNames, finding.ChordName)
		}
		degrees = append(degrees, map[string]any{
			"degree":     degree,
			"chordNames": chordNames,
			"readings":   findReadings(findings),
		})
	}
	return writeJSON(map[string]any{
		"scale":   scaleToMap(builtScale),
		"degrees": degrees,
	})
}

func runScaleFind(args []string) error {
	flags := newFlagSet("scale find")
	keysRaw := flags.String("keys", "", "键位集合，逗号分隔（如 0,2,4,5,7,9,11）")
	modesRaw := flags.String("modes", "", "调式过滤，逗号分隔")
	excludeRoot := flags.Int("exclude-root", -1, "排除某根音读法；-1 = 不排除")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：键位列表
	if err := positionalList(flags, 0, keysRaw); err != nil {
		return err
	}
	pianoKeyIds, err := parseIntList(*keysRaw)
	if err != nil {
		return err
	}
	options := &find.ScaleHashOptions{ScaleModeIds: parseTagList(*modesRaw)}
	if *excludeRoot >= 0 {
		excludedRoot := *excludeRoot
		options.ExcludeAsRoot = &excludedRoot
	}
	readings := find.FindByScaleHash(pianoKeyIds, options)
	readingMaps := make([]map[string]any, 0, len(readings))
	for _, reading := range readings {
		readingMaps = append(readingMaps, map[string]any{
			"scaleName": reading.ScaleName,
			"entry":     reading.Entry,
		})
	}
	return writeJSON(map[string]any{
		"input":    pianoKeyIds,
		"readings": readingMaps,
	})
}

func runScaleNotesIn(args []string) error {
	flags := newFlagSet("scale notes-in")
	keysRaw := flags.String("keys", "", "键位列表，逗号分隔")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式 ID")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：键位列表
	if err := positionalList(flags, 0, keysRaw); err != nil {
		return err
	}
	pianoKeyIds, err := parseIntList(*keysRaw)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"keys":    pianoKeyIds,
		"root":    *rootPianoKeyId,
		"mode":    *modeId,
		"inScale": find.AreNotesInScale(pianoKeyIds, *rootPianoKeyId, *modeId),
	})
}

func runScaleNotesInAll(args []string) error {
	flags := newFlagSet("scale notes-in-all")
	keysRaw := flags.String("keys", "", "键位列表，逗号分隔")
	modesRaw := flags.String("modes", "", "调式过滤，逗号分隔")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：键位列表
	if err := positionalList(flags, 0, keysRaw); err != nil {
		return err
	}
	pianoKeyIds, err := parseIntList(*keysRaw)
	if err != nil {
		return err
	}
	results := find.FindNotesInScales(pianoKeyIds, &find.NotesInScalesOptions{ScaleModeIds: parseTagList(*modesRaw)})
	entries := make([]map[string]any, 0, len(results))
	for _, result := range results {
		noteDegrees := make([]map[string]any, 0, len(result.NoteDegrees))
		for _, noteDegree := range result.NoteDegrees {
			noteDegrees = append(noteDegrees, map[string]any{
				"pianoKeyId": noteDegree.PianoKeyId,
				"degree":     noteDegree.Degree,
				"alter":      noteDegree.Alter,
			})
		}
		entries = append(entries, map[string]any{
			"instance":    instanceBrief(result.Instance),
			"noteDegrees": noteDegrees,
		})
	}
	return writeJSON(map[string]any{
		"input":   pianoKeyIds,
		"matches": entries,
	})
}

func runScaleDegreeOf(args []string) error {
	flags := newFlagSet("scale degree-of")
	pianoKeyId := flags.Int("key", 0, "查询的 pianoKeyId")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式 ID")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：键位（可选跟主音、调式）
	if err := positionalInt(flags, 0, pianoKeyId); err != nil {
		return err
	}
	if err := positionalInt(flags, 1, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 2, modeId); err != nil {
		return err
	}
	builtScale, err := scale.NewScale(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	degree, alter, ok := builtScale.GetDegreeAndAlter(*pianoKeyId)
	return writeJSON(map[string]any{
		"pianoKeyId": *pianoKeyId,
		"inScale":    ok,
		"degree":     degree,
		"alter":      alter,
	})
}

func runScaleDegreeInAll(args []string) error {
	flags := newFlagSet("scale degree-in-all")
	pianoKeyId := flags.Int("key", 0, "查询的 pianoKeyId")
	modesRaw := flags.String("modes", "", "调式过滤，逗号分隔")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：键位
	if err := positionalInt(flags, 0, pianoKeyId); err != nil {
		return err
	}
	results := find.FindNoteDegreeInAllScales(
		*pianoKeyId,
		&find.NotesInScalesOptions{ScaleModeIds: parseTagList(*modesRaw)},
	)
	entries := make([]map[string]any, 0, len(results))
	for _, result := range results {
		entries = append(entries, map[string]any{
			"instance": instanceBrief(result.Instance),
			"degree":   result.Degree,
			"alter":    result.Alter,
		})
	}
	return writeJSON(map[string]any{
		"pianoKeyId": *pianoKeyId,
		"matches":    entries,
	})
}

func runScaleByDegrees(args []string) error {
	flags := newFlagSet("scale by-degrees")
	constraintsRaw := flags.String("at", "", "度数位置约束，格式 度=键，逗号分隔（如 1=0,3=4,5=7）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：约束串（如 1=0,3=4）
	if err := positionalList(flags, 0, constraintsRaw); err != nil {
		return err
	}
	if *constraintsRaw == "" {
		return fmt.Errorf("--at 不能为空，示例: --at 1=0,3=4,5=7")
	}
	constraints := []find.DegreePositionConstraint{}
	for _, pair := range strings.Split(*constraintsRaw, ",") {
		parts := strings.Split(strings.TrimSpace(pair), "=")
		if len(parts) != 2 {
			return fmt.Errorf("约束格式错误 %q，应为 度=键", pair)
		}
		degree, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return fmt.Errorf("度数解析失败 %q: %w", parts[0], err)
		}
		pianoKeyId, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return fmt.Errorf("键位解析失败 %q: %w", parts[1], err)
		}
		constraints = append(constraints, find.DegreePositionConstraint{As: degree, PianoKeyId: pianoKeyId})
	}
	results := find.FindScaleByDegreePositions(constraints)
	entries := make([]map[string]any, 0, len(results))
	for _, result := range results {
		entries = append(entries, map[string]any{
			"rootPianoKey":       result.RootNotePianoKey,
			"scaleModeId":        result.ScaleModeId,
			"pianoKeyIds":        result.NotesPianoKeyList,
			"orderedPianoKeyIds": result.OrderedNotesPianoKeyList,
		})
	}
	return writeJSON(map[string]any{
		"constraints": constraints,
		"matches":     entries,
	})
}

func runScaleNoteByDegree(args []string) error {
	flags := newFlagSet("scale note-by-degree")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式 ID")
	degree := flags.Int("degree", 1, "级数（1-7）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：主音 + 调式 + 级数
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	if err := positionalInt(flags, 2, degree); err != nil {
		return err
	}
	builtScale, err := scale.NewScale(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	degreePianoKeyId, err := builtScale.GetPianoKeyIdByDegree(*degree)
	if err != nil {
		return err
	}
	degreeAlter := builtScale.GetAlterByDegree(*degree)
	octaveValue := 4
	spellings, err := note.GetNoteByPianoKeyId(degreePianoKeyId, &note.ByPianoKeyIdConfig{Octave: &octaveValue})
	if err != nil {
		return err
	}
	spellMaps := make([]map[string]any, 0, len(spellings))
	for _, spelling := range spellings {
		spellMaps = append(spellMaps, noteToMap(spelling))
	}
	return writeJSON(map[string]any{
		"degree":     *degree,
		"pianoKeyId": degreePianoKeyId,
		"alter":      degreeAlter,
		"spellings":  spellMaps,
	})
}

func runScaleRootNote(args []string) error {
	flags := newFlagSet("scale root-note")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式 ID")
	octave := flags.Int("octave", 4, "输出八度")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：主音 + 调式
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	builtScale, err := scale.NewScale(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	octaveValue := *octave
	spellings, err := note.GetNoteByPianoKeyId(*rootPianoKeyId, &note.ByPianoKeyIdConfig{Octave: &octaveValue})
	if err != nil {
		return err
	}
	spellMaps := make([]map[string]any, 0, len(spellings))
	for _, spelling := range spellings {
		spellMaps = append(spellMaps, noteToMap(spelling))
	}
	return writeJSON(map[string]any{
		"scale":     scaleToMap(builtScale),
		"spellings": spellMaps,
	})
}

func runScaleAlterSum(args []string) error {
	flags := newFlagSet("scale alter-sum")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式 ID")
	step := flags.String("step", "", "查询音名（如 F）")
	alter := flags.Int("alter", 99, "查询音的变音基数（99 = 未提供，由调内拼写决定）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if *step == "" {
		return fmt.Errorf("--step 不能为空（音名 C-B）")
	}
	// 位置参数：主音 + 调式
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	builtScale, err := scale.NewScale(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	var alterSum int
	if *alter != 99 {
		explicitAlter := *alter
		alterSum, err = builtScale.GetAlterSum(*step, explicitAlter)
	} else {
		alterSum, err = builtScale.GetAlterSum(*step)
	}
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"scale":    scaleToMap(builtScale),
		"step":     *step,
		"alterSum": alterSum,
	})
}

func runScaleModeInfo(args []string) error {
	flags := newFlagSet("scale mode-info")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式 ID")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：调式 ID
	if err := positionalString(flags, 0, modeId); err != nil {
		return err
	}
	modeMeta, err := scalemode.MetaById(*modeId)
	if err != nil {
		return err
	}
	return writeJSON(modeToMap(modeMeta))
}

func runScaleModes(args []string) error {
	flags := newFlagSet("scale modes")
	tagsRaw := flags.String("tags", "", "标签过滤，逗号分隔")
	groupId := flags.String("group", "", "同组调式（给一个调式 ID，返回同组全部）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：标签列表
	if err := positionalList(flags, 0, tagsRaw); err != nil {
		return err
	}
	if *groupId != "" {
		return writeJSON(map[string]any{
			"group": scalemode.GroupOf(*groupId),
		})
	}
	metas := allModeMetas(parseTagList(*tagsRaw))
	modeMaps := make([]map[string]any, 0, len(metas))
	for _, modeMeta := range metas {
		modeMaps = append(modeMaps, modeToMap(modeMeta))
	}
	return writeJSON(map[string]any{
		"count": len(modeMaps),
		"modes": modeMaps,
	})
}
