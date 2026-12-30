package main

// cmd_chord.go —— v6.0 chord 域：
// create / find / parse / format / simplify / degree / spellings / notes-in / chroma / find-weighted / transform / formulas
import (
	"fmt"
	"strconv"
	"strings"

	chord "github.com/guohub8080/music12/go/v6/chord"
	chordformula "github.com/guohub8080/music12/go/v6/chordformula"
	find "github.com/guohub8080/music12/go/v6/find"
	interval "github.com/guohub8080/music12/go/v6/interval"
)

func dispatchChord(verb string, args []string) error {
	switch verb {
	case "create":
		return runChordCreate(args)
	case "find":
		return runChordFind(args)
	case "parse":
		return runChordParse(args)
	case "format":
		return runChordFormat(args)
	case "simplify":
		return runChordSimplify(args)
	case "degree":
		return runChordDegree(args)
	case "spellings":
		return runChordSpellings(args)
	case "notes-in":
		return runChordNotesIn(args)
	case "chroma":
		return runChordChroma(args)
	case "find-weighted":
		return runChordFindWeighted(args)
	case "transform":
		return runChordTransform(args)
	case "formulas":
		return runChordFormulas(args)
	default:
		return fmt.Errorf("未知 chord 动词 %q（可用: create find parse format simplify degree spellings notes-in chroma find-weighted transform formulas）", verb)
	}
}

func chordToMap(builtChord *chord.Chord, includeSpellings bool) map[string]any {
	var matchedFormula any = nil
	if fid := builtChord.MatchedFormulaId(); fid != "" {
		matchedFormula = fid
	}
	out := map[string]any{
		"rootPianoKeyId":     builtChord.RootPianoKeyId,
		"skeletonId":         builtChord.SkeletonId(),
		"triadSkeletonId":    builtChord.TriadSkeletonId(),
		"isSkeleton":         builtChord.IsSkeleton(),
		"hasDecorations":     builtChord.HasDecorations(),
		"isTransformed":      builtChord.IsTransformed(),
		"matchedFormulaId":   matchedFormula,
		"name":               builtChord.Name(),
		"cnName":             builtChord.CnName(),
		"baseSymbol":         builtChord.BaseSymbol(),
		"scoreSymbol":        builtChord.ScoreSymbol(),
		"pianoKeyIds":        builtChord.PianoKeyIds(),
		"pianoKeyIdsSorted":  builtChord.PianoKeyIdsSorted(),
		"keyMask":            builtChord.KeyMask(),
		"notesNum":           builtChord.NotesNum(),
		"degreeToPianoKeyId": builtChord.DegreeToPianoKeyId(),
		"intervalList":       builtChord.IntervalList(),
		"intervalPanel":      builtChord.IntervalPanel(),
		"decorations":        builtChord.Decorations(),
	}
	if includeSpellings {
		out["spellings"] = builtChord.GetSpellings()
	}
	return out
}

func runChordCreate(args []string) error {
	flags := newFlagSet("chord create")
	rootPianoKeyId := flags.Int("root", 0, "根音 pianoKeyId (0-11)")
	skeletonId := flags.String("skeleton", "maj3", "18 原子骨架 ID（如 dom7 / maj7 / halfdim7）")
	sets := flags.String("set", "", "变换串，逗号分隔（如 \"#5,b9\"）")
	extVal := flags.Int("ext", 0, "三度高叠延伸（9 / 11 / 13，0=不延伸）")
	omitRaw := flags.String("omit", "", "省略音度数，逗号分隔（如 5）")
	susDegree := flags.Int("sus", 0, "挂留度数（2 或 4，0=不挂留）")
	includeSpellings := flags.Bool("spellings", false, "附加第三层五线谱拼写列表")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalInt(flags, 0, rootPianoKeyId); err != nil {
		return err
	}
	if err := positionalString(flags, 1, skeletonId); err != nil {
		return err
	}
	builtChord, err := chord.New(*rootPianoKeyId, chord.SkeletonId(*skeletonId))
	if err != nil {
		return err
	}
	if *extVal != 0 {
		if _, err := builtChord.Ext(*extVal); err != nil {
			return err
		}
	}
	if *sets != "" {
		rawTokens := strings.Split(*sets, ",")
		setInputs := make([]any, 0, len(rawTokens))
		for _, tok := range rawTokens {
			trimmed := strings.TrimSpace(tok)
			if trimmed == "" {
				continue
			}
			if n, convErr := strconv.Atoi(trimmed); convErr == nil {
				setInputs = append(setInputs, n)
			} else {
				setInputs = append(setInputs, trimmed)
			}
		}
		if len(setInputs) > 0 {
			if _, err := builtChord.Set(setInputs...); err != nil {
				return err
			}
		}
	}
	if *omitRaw != "" {
		omits, err := parseIntList(*omitRaw)
		if err != nil {
			return err
		}
		if len(omits) > 0 {
			if _, err := builtChord.SetOmit(omits...); err != nil {
				return err
			}
		}
	}
	if *susDegree != 0 {
		if _, err := builtChord.SetSus(*susDegree); err != nil {
			return err
		}
	}
	return writeJSON(chordToMap(builtChord, *includeSpellings))
}

func runChordFind(args []string) error {
	flags := newFlagSet("chord find")
	midiRaw := flags.String("midi", "", "MIDI 音高列表，逗号分隔（如 60,64,67）")
	isStrict := flags.Bool("strict", false, "只留完全匹配")
	rootPianoKeyId := flags.Int("root", -1, "指定根音 pianoKeyId；-1 = 不限")
	onlyRootPos := flags.Bool("only-root-position", false, "只留原位读法（root == bass）")
	fallback := flags.String("fallback", "", "降级策略（空 | pcset）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalList(flags, 0, midiRaw); err != nil {
		return err
	}
	midiList, err := parseIntList(*midiRaw)
	if err != nil {
		return err
	}
	config := &find.FindConfig{
		IsStrict:         *isStrict,
		OnlyRootPosition: *onlyRootPos,
		Fallback:         *fallback,
	}
	if *rootPianoKeyId >= 0 {
		specifiedRoot := *rootPianoKeyId
		config.RootPianoKeyId = &specifiedRoot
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

func runChordParse(args []string) error {
	flags := newFlagSet("chord parse")
	symbol := flags.String("symbol", "", "和弦符号（Pop/Jazz/Harte/哨兵，如 Cmaj7#11 或 G:maj(6)/5）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalString(flags, 0, symbol); err != nil {
		return err
	}
	parsed, err := chord.ParseChordSymbol(*symbol)
	if err != nil {
		return err
	}
	return writeJSON(parsed)
}

func resolveCLIChordTarget(symbol string, root int, formula string, bass int) (find.ChordDisplayTarget, error) {
	if symbol != "" {
		return chord.ParseChordSymbol(symbol)
	}
	in := find.FormatChordInput{
		RootPianoKeyId: root,
		FormulaId:      formula,
	}
	if bass >= 0 {
		in.BassPianoKeyId = find.IntPtr(bass)
	}
	return in, nil
}

func runChordFormat(args []string) error {
	flags := newFlagSet("chord format")
	symbol := flags.String("symbol", "", "源和弦符号（与 --root/--formula 二选一）")
	root := flags.Int("root", 0, "根音 pianoKeyId (0-11)")
	formula := flags.String("formula", "maj3", "公式 ID（如 maj7 / power5）")
	bass := flags.Int("bass", -1, "低音 pianoKeyId（-1=无转位）")
	prefer := flags.String("prefer", "mixed", "黑键偏好：mixed | sharp | flat | pianoKeySymbol")
	style := flags.String("style", "score", "符号风格：score | ascii")
	quality := flags.String("quality", "standard", "大七风格：standard | short | jazz")
	keyTonic := flags.Int("key-tonic", -1, "调性上下文主音 pianoKeyId（-1=无）")
	keyMode := flags.String("key-mode", "major", "调性上下文大小调：major | minor")
	noTransform := flags.Bool("no-transform", false, "省略 transform 括号")
	noBass := flags.Bool("no-bass", false, "省略 /低音")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalString(flags, 0, symbol); err != nil {
		return err
	}
	target, err := resolveCLIChordTarget(*symbol, *root, *formula, *bass)
	if err != nil {
		return err
	}
	opts := &find.FormatChordOptions{
		Prefer:           find.AccidentalPreference(*prefer),
		Style:            find.ChordSymbolStyle(*style),
		QualityStyle:     find.ChordQualityStyle(*quality),
		IncludeTransform: find.BoolPtr(!*noTransform),
		IncludeBass:      find.BoolPtr(!*noBass),
	}
	if *keyTonic >= 0 {
		opts.KeyContext = &find.KeyContext{TonicPianoKeyId: *keyTonic, Mode: *keyMode}
	}
	formatted, err := find.FormatChordSymbol(target, opts)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{"formatted": formatted})
}

func runChordSimplify(args []string) error {
	flags := newFlagSet("chord simplify")
	symbol := flags.String("symbol", "", "源和弦符号（与 --root/--formula 二选一）")
	root := flags.Int("root", 0, "根音 pianoKeyId (0-11)")
	formula := flags.String("formula", "maj13#11", "公式 ID")
	bass := flags.Int("bass", -1, "低音 pianoKeyId")
	level := flags.Int("level", 2, "简化档位（0..3）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalString(flags, 0, symbol); err != nil {
		return err
	}
	if err := positionalInt(flags, 1, level); err != nil {
		return err
	}
	target, err := resolveCLIChordTarget(*symbol, *root, *formula, *bass)
	if err != nil {
		return err
	}
	simplified, err := find.SimplifyChord(target, *level)
	if err != nil {
		return err
	}
	formatted, _ := find.FormatChordSymbol(simplified, nil)
	return writeJSON(map[string]any{
		"level":      *level,
		"simplified": simplified,
		"formatted":  formatted,
	})
}

func runChordDegree(args []string) error {
	flags := newFlagSet("chord degree")
	symbol := flags.String("symbol", "", "源和弦符号（与 --root/--formula 二选一）")
	root := flags.Int("root", 0, "根音 pianoKeyId (0-11)")
	formula := flags.String("formula", "maj3", "公式 ID")
	bass := flags.Int("bass", -1, "低音 pianoKeyId")
	tonic := flags.Int("tonic", 0, "调性主音 pianoKeyId (0-11)")
	mode := flags.String("mode", "major", "调性模式：major | minor")
	system := flags.String("system", "roman", "体系：roman | nashville")
	style := flags.String("style", "score", "风格：score | ascii")
	quality := flags.String("quality", "standard", "大七风格：standard | short | jazz")
	noBass := flags.Bool("no-bass", false, "省略 /低音级数")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalString(flags, 0, symbol); err != nil {
		return err
	}
	target, err := resolveCLIChordTarget(*symbol, *root, *formula, *bass)
	if err != nil {
		return err
	}
	degreeStr, err := find.FormatChordDegree(
		target,
		find.KeyContext{TonicPianoKeyId: *tonic, Mode: *mode},
		&find.FormatDegreeOptions{
			System:       find.DegreeNotationSystem(*system),
			Style:        find.ChordSymbolStyle(*style),
			QualityStyle: find.ChordQualityStyle(*quality),
			IncludeBass:  find.BoolPtr(!*noBass),
		},
	)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{"degree": degreeStr})
}

func runChordSpellings(args []string) error {
	flags := newFlagSet("chord spellings")
	root := flags.Int("root", 0, "根音 pianoKeyId (0-11)")
	skeleton := flags.String("skeleton", "maj3", "18 原子骨架 ID")
	symbol := flags.String("symbol", "", "直接由符号构造和弦（优先于 --root/--skeleton）")
	step := flags.String("step", "", "指定第三层根音字母（如 F / G）")
	alter := flags.Int("alter", 99, "指定根音变音（99=按 step 自动推导）")
	prefer := flags.String("prefer", "flat", "首选拼写偏好：flat | sharp")
	octave := flags.Int("octave", 4, "根音逻辑八度（用于展开具体 Note 列表）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if *symbol == "" {
		if flags.NArg() == 1 {
			*symbol = flags.Arg(0)
		} else if flags.NArg() >= 2 {
			if err := positionalInt(flags, 0, root); err != nil {
				return err
			}
			if err := positionalString(flags, 1, skeleton); err != nil {
				return err
			}
		}
	}
	var c *chord.Chord
	var err error
	if *symbol != "" {
		c, err = chord.FromSymbol(*symbol)
	} else {
		c, err = chord.New(*root, chord.SkeletonId(*skeleton))
	}
	if err != nil {
		return err
	}
	if *step != "" {
		var altPtr *int
		if *alter != 99 {
			v := *alter
			altPtr = &v
		}
		sp, spErr := c.GetSpelling(*step, altPtr)
		if spErr != nil {
			return spErr
		}
		notes, nErr := chord.SpellingToNotes(sp, *octave)
		if nErr != nil {
			return nErr
		}
		noteMaps := make([]map[string]any, len(notes))
		for i, n := range notes {
			noteMaps[i] = noteToMap(n)
		}
		return writeJSON(map[string]any{
			"spelling": sp,
			"notes":    noteMaps,
		})
	}
	pref := c.GetPreferredSpelling(*prefer)
	notes, err := chord.SpellingToNotes(pref, *octave)
	if err != nil {
		return err
	}
	noteMaps := make([]map[string]any, len(notes))
	for i, n := range notes {
		noteMaps[i] = noteToMap(n)
	}
	return writeJSON(map[string]any{
		"preferred": pref,
		"notes":     noteMaps,
		"spellings": c.GetSpellings(),
	})
}

func runChordNotesIn(args []string) error {
	flags := newFlagSet("chord notes-in")
	keysRaw := flags.String("keys", "", "键位或符号列表，逗号分隔（如 C,E 或 0,4）")
	scope := flags.String("scope", "skeletons", "候选范围：skeletons | all")
	formulasRaw := flags.String("formulas", "", "限定公式 ID 列表，逗号分隔（含 power5）")
	excludeRaw := flags.String("exclude-roots", "", "排除的根音列表，逗号分隔")
	includeOwnRoot := flags.Bool("include-own-root", false, "单音查询时保留以该音为根音的和弦")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalList(flags, 0, keysRaw); err != nil {
		return err
	}
	opts := &find.FindNotesInChordsOptions{
		Scope:          find.ChordNotesScope(*scope),
		FormulaIds:     parseTagList(*formulasRaw),
		ExcludeRoots:   parsePianoKeyTokenList(*excludeRaw),
		IncludeOwnRoot: *includeOwnRoot,
	}
	results, err := find.FindNotesInChords(parsePianoKeyTokenList(*keysRaw), opts)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"count":   len(results),
		"matches": results,
	})
}

func runChordChroma(args []string) error {
	flags := newFlagSet("chord chroma")
	chromaRaw := flags.String("chroma", "", "12 维非负 Chroma 向量，逗号分隔")
	bassRaw := flags.String("bass", "", "可选 12 维低音 Chroma 向量，逗号分隔")
	preset := flags.String("preset", "standard51", "词表预设：triad | pop14 | skeleton18 | standard51 | all97")
	topK := flags.Int("top-k", 5, "返回前 K 条候选")
	tagsRaw := flags.String("tags", "", "标签过滤，逗号分隔")
	noPower := flags.Bool("no-power", false, "排除 power5 强力和弦模板")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalList(flags, 0, chromaRaw); err != nil {
		return err
	}
	chromaVec, err := parseFloatList(*chromaRaw)
	if err != nil {
		return err
	}
	cfg := &find.ChromaScoreConfig{
		Preset:            find.ChromaPreset(*preset),
		TopK:              find.IntPtr(*topK),
		Tags:              parseTagList(*tagsRaw),
		IncludePowerChord: find.BoolPtr(!*noPower),
	}
	if *bassRaw != "" {
		bassVec, bErr := parseFloatList(*bassRaw)
		if bErr != nil {
			return bErr
		}
		cfg.BassChroma = bassVec
	}
	cands, err := find.ScoreChroma(chromaVec, cfg)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"candidates": cands,
	})
}

func runChordFindWeighted(args []string) error {
	flags := newFlagSet("chord find-weighted")
	notesRaw := flags.String("notes", "", "带权 MIDI 列表，格式 midi[:weight]，逗号分隔（如 60:1,64:1,67:1）")
	preset := flags.String("preset", "standard51", "词表预设")
	topK := flags.Int("top-k", 5, "返回前 K 条候选")
	tagsRaw := flags.String("tags", "", "标签过滤")
	noPower := flags.Bool("no-power", false, "排除 power5 模板")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	if err := positionalList(flags, 0, notesRaw); err != nil {
		return err
	}
	var wNotes []find.WeightedMidiNote
	if strings.TrimSpace(*notesRaw) != "" {
		for _, tok := range strings.Split(*notesRaw, ",") {
			trimmed := strings.TrimSpace(tok)
			if trimmed == "" {
				continue
			}
			parts := strings.Split(trimmed, ":")
			midiVal, mErr := strconv.Atoi(strings.TrimSpace(parts[0]))
			if mErr != nil {
				return fmt.Errorf("无法解析 MIDI 值 %q: %w", parts[0], mErr)
			}
			wn := find.WeightedMidiNote{Midi: midiVal}
			if len(parts) == 2 {
				w, wErr := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
				if wErr != nil {
					return fmt.Errorf("无法解析权重 %q: %w", parts[1], wErr)
				}
				wn.Weight = find.Float64Ptr(w)
			} else if len(parts) > 2 {
				return fmt.Errorf("带权音符格式错误 %q（期望 midi 或 midi:weight）", trimmed)
			}
			wNotes = append(wNotes, wn)
		}
	}
	cands, err := find.FindChordWeighted(wNotes, &find.ChromaScoreConfig{
		Preset:            find.ChromaPreset(*preset),
		TopK:              find.IntPtr(*topK),
		Tags:              parseTagList(*tagsRaw),
		IncludePowerChord: find.BoolPtr(!*noPower),
	})
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"candidates": cands,
	})
}

func runChordTransform(args []string) error {
	flags := newFlagSet("chord transform")
	rootPianoKeyId := flags.Int("root", 0, "原和弦根音 pianoKeyId")
	formulaId := flags.String("formula", "maj3", "原和弦骨架或公式 ID")
	givenRaw := flags.String("keys", "", "实际按下的键位列表，逗号分隔（如 0,4,10）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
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
	originChord, err := chord.UnpackFormulaToChord(*rootPianoKeyId, *formulaId)
	if err != nil {
		return err
	}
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
		"origin":           chordToMap(originChord, false),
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
