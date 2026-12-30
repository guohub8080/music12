package main

// cmd_scale.go —— v6.0 scale 域：
// create / spellings / profiles / degree-chord / all-chords / find / notes-in /
// degree-of / by-degrees / note-by-degree / mode-info / modes
import (
	"fmt"
	"strconv"
	"strings"

	find "github.com/guohub8080/music12/go/v6/find"
	note "github.com/guohub8080/music12/go/v6/note"
	scale "github.com/guohub8080/music12/go/v6/scale"
	scalemode "github.com/guohub8080/music12/go/v6/scalemode"
)

func dispatchScale(verb string, args []string) error {
	switch verb {
	case "create":
		return runScaleCreate(args)
	case "spellings":
		return runScaleSpellings(args)
	case "profiles":
		return runScaleProfiles(args)
	case "degree-chord":
		return runScaleDegreeChord(args)
	case "all-chords":
		return runScaleAllChords(args)
	case "find":
		return runScaleFind(args)
	case "notes-in":
		return runScaleNotesIn(args)
	case "degree-of":
		return runScaleDegreeOf(args)
	case "by-degrees":
		return runScaleByDegrees(args)
	case "note-by-degree":
		return runScaleNoteByDegree(args)
	case "mode-info":
		return runScaleModeInfo(args)
	case "modes":
		return runScaleModes(args)
	default:
		return fmt.Errorf("未知 scale 动词 %q（可用: create spellings profiles degree-chord all-chords find notes-in degree-of by-degrees note-by-degree mode-info modes）", verb)
	}
}

func scaleToMap(builtScale *scale.Scale, includeSpellings bool) map[string]any {
	out := map[string]any{
		"rootPianoKeyId":     builtScale.RootPianoKeyId(),
		"scaleModeId":        builtScale.ScaleModeId(),
		"profileId":          builtScale.ProfileId(),
		"modeName":           builtScale.ModeName(),
		"tonicQuality":       builtScale.TonicQuality(),
		"pianoKeyIds":        builtScale.PianoKeyIds(),
		"pianoKeyIdsSorted":  builtScale.PianoKeyIdsSorted(),
		"keyMask":            builtScale.KeyMask(),
		"degreeToPianoKeyId": builtScale.DegreeToPianoKeyId(),
		"degreeAlterations":  builtScale.DegreeAlterations(),
		"profile":            builtScale.Profile(),
		"profileIds":         builtScale.Mode().ProfileIds,
	}
	if includeSpellings {
		out["spellings"] = builtScale.GetSpellings()
	}
	return out
}

func runScaleCreate(args []string) error {
	flags := newFlagSet("scale create")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId (0-11)")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式/档案/别名 ID（如 DORIAN / YA_YUE_YU）")
	includeSpellings := flags.Bool("spellings", false, "附加第三层五线谱拼写列表")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	builtScale, err := scale.New(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	return writeJSON(scaleToMap(builtScale, *includeSpellings))
}

func runScaleSpellings(args []string) error {
	flags := newFlagSet("scale spellings")
	rootPianoKeyId := flags.Int("root", 0, "主音 pianoKeyId (0-11)")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式/档案 ID")
	step := flags.String("step", "", "指定第三层根音字母（如 C / D）")
	alter := flags.Int("alter", 99, "指定根音变音（99=按 step 自动推导）")
	prefer := flags.String("prefer", "flat", "首选拼写偏好：flat | sharp")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	builtScale, err := scale.New(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	if *step != "" {
		var altPtr *int
		if *alter != 99 {
			v := *alter
			altPtr = &v
		}
		sp, spErr := builtScale.GetSpelling(*step, altPtr)
		if spErr != nil {
			return spErr
		}
		return writeJSON(map[string]any{
			"scaleModeId": builtScale.ScaleModeId(),
			"spelling":    sp,
		})
	}
	return writeJSON(map[string]any{
		"scaleModeId": builtScale.ScaleModeId(),
		"preferred":   builtScale.GetPreferredSpelling(*prefer),
		"spellings":   builtScale.GetSpellings(),
	})
}

func runScaleProfiles(args []string) error {
	flags := newFlagSet("scale profiles")
	profileId := flags.String("id", "", "精确查询单张 63 档案 ID（如 YA_YUE_YU）")
	modeId := flags.String("mode", "", "查询某唯一结构下的全部 1:N 同构档案卡（如 DORIAN）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if *profileId == "" && *modeId == "" && flags.NArg() >= 1 {
		arg := flags.Arg(0)
		if _, err := scalemode.GetScaleProfileById(arg); err == nil {
			*profileId = arg
		} else {
			*modeId = arg
		}
	}
	if *profileId != "" {
		p, err := scalemode.GetScaleProfileById(*profileId)
		if err != nil {
			return err
		}
		return writeJSON(p)
	}
	if *modeId != "" {
		ps, err := scalemode.GetScaleProfiles(*modeId)
		if err != nil {
			return err
		}
		return writeJSON(map[string]any{
			"count":    len(ps),
			"profiles": ps,
		})
	}
	all := scalemode.AllProfiles()
	return writeJSON(map[string]any{
		"count":    len(all),
		"profiles": all,
	})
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
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	if err := positionalInt(flags, 2, degree); err != nil {
		return err
	}
	builtScale, err := scale.New(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	var findings []find.ChordFindResult
	if *seventh {
		findings, err = builtScale.GetScaleDegreeChord7(*degree)
	} else {
		findings, err = builtScale.GetScaleDegreeChord3(*degree)
	}
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"scale":    scaleToMap(builtScale, false),
		"degree":   *degree,
		"seventh":  *seventh,
		"readings": chordFindReadings(findings),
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
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	builtScale, err := scale.New(*rootPianoKeyId, *modeId)
	if err != nil {
		return err
	}
	degrees := make([]map[string]any, 0, 7)
	for degree := 1; degree <= 7; degree++ {
		var findings []find.ChordFindResult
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
			"readings":   chordFindReadings(findings),
		})
	}
	return writeJSON(map[string]any{
		"scale":   scaleToMap(builtScale, false),
		"degrees": degrees,
	})
}

func runScaleFind(args []string) error {
	flags := newFlagSet("scale find")
	keysRaw := flags.String("keys", "", "键位集合，逗号分隔（如 0,2,4,5,7,9,11）")
	scopeRaw := flags.String("scope", "", "7 档冷热范围预设，支持逗号并集（默认 all）")
	modesRaw := flags.String("modes", "", "调式/档案过滤，逗号分隔")
	excludeRoot := flags.Int("exclude-root", -1, "排除某根音读法；-1 = 不排除")
	includeSpellings := flags.Bool("spellings", false, "附加每条读法的第三层拼写")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalList(flags, 0, keysRaw); err != nil {
		return err
	}
	pianoKeyIds, err := parseIntList(*keysRaw)
	if err != nil {
		return err
	}
	options := &find.ScaleHashOptions{
		Scopes:       parseScaleScopes(*scopeRaw),
		ScaleModeIds: parseTagList(*modesRaw),
	}
	if *excludeRoot >= 0 {
		excludedRoot := *excludeRoot
		options.ExcludeAsRoot = &excludedRoot
	}
	readings, err := find.FindByScaleHash(pianoKeyIds, options)
	if err != nil {
		return err
	}
	readingMaps := make([]map[string]any, 0, len(readings))
	for i := range readings {
		r := &readings[i]
		item := map[string]any{
			"rootPianoKeyId":     r.RootPianoKeyId,
			"rootPianoKeySymbol": r.RootPianoKeySymbol,
			"scaleModeId":        r.ScaleModeId,
			"activeProfileId":    r.ActiveProfileId,
			"cnName":             r.CnName,
			"scaleName":          r.ScaleName,
			"tonicQuality":       r.TonicQuality,
			"forte":              r.Forte,
			"profileIds":         r.ProfileIds,
			"pianoKeyIds":        r.PianoKeyIds,
			"entry":              r.Entry,
		}
		if *includeSpellings {
			sp, spErr := r.Spellings()
			if spErr != nil {
				return spErr
			}
			item["spellings"] = sp
		}
		readingMaps = append(readingMaps, item)
	}
	return writeJSON(map[string]any{
		"input":    pianoKeyIds,
		"readings": readingMaps,
	})
}

func runScaleNotesIn(args []string) error {
	flags := newFlagSet("scale notes-in")
	keysRaw := flags.String("keys", "", "键位或符号列表，逗号分隔（如 C,E 或 0,4）")
	scopeRaw := flags.String("scope", "majorMinor", "7 档范围预设，逗号并集（major|minor|majorMinor|diatonic|western|pentatonic|all）")
	modesRaw := flags.String("modes", "", "精确限定调式/档案 ID，逗号分隔（优先于 --scope）")
	excludeRaw := flags.String("exclude-roots", "", "显式排除主音列表，逗号分隔")
	includeOwnRoot := flags.Bool("include-own-root", false, "单音查询时保留以该音为主音的调式")
	limit := flags.Int("limit", -1, "最大返回条数上限（-1=不限）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalList(flags, 0, keysRaw); err != nil {
		return err
	}
	opts := &find.FindNotesInScalesOptions{
		Scopes:         parseScaleScopes(*scopeRaw),
		ScaleModeIds:   parseTagList(*modesRaw),
		ExcludeRoots:   parsePianoKeyTokenList(*excludeRaw),
		IncludeOwnRoot: *includeOwnRoot,
	}
	if *limit >= 0 {
		v := *limit
		opts.Limit = &v
	}
	results, err := find.FindNotesInScales(parsePianoKeyTokenList(*keysRaw), opts)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"count":   len(results),
		"matches": results,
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
	if err := positionalInt(flags, 0, pianoKeyId); err != nil {
		return err
	}
	if err := positionalInt(flags, 1, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 2, modeId); err != nil {
		return err
	}
	builtScale, err := scale.New(*rootPianoKeyId, *modeId)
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

func runScaleByDegrees(args []string) error {
	flags := newFlagSet("scale by-degrees")
	constraintsRaw := flags.String("at", "", "度数位置约束，格式 度=键，逗号分隔（如 1=0,3=4,5=7）")
	scopeRaw := flags.String("scope", "", "7 档冷热范围预设，支持逗号并集（默认 all）")
	modesRaw := flags.String("modes", "", "限定调式/档案 ID，逗号分隔")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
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
	var opts *find.FindScaleByDegreePositionsOptions
	if *scopeRaw != "" || *modesRaw != "" {
		opts = &find.FindScaleByDegreePositionsOptions{
			Scopes:       parseScaleScopes(*scopeRaw),
			ScaleModeIds: parseTagList(*modesRaw),
		}
	}
	results, err := find.FindScaleByDegreePositions(constraints, opts)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"constraints": constraints,
		"matches":     results,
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
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, modeId); err != nil {
		return err
	}
	if err := positionalInt(flags, 2, degree); err != nil {
		return err
	}
	builtScale, err := scale.New(*rootPianoKeyId, *modeId)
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

func runScaleModeInfo(args []string) error {
	flags := newFlagSet("scale mode-info")
	modeId := flags.String("mode", "NATURAL_MAJOR", "调式/档案 ID")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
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
