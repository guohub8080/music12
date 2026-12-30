package main

// cmd_note.go —— note 域：create / from-key / move / gap / between / random
import (
	"fmt"

	factory "github.com/guohub8080/music12/go/v6/factory"
	interval "github.com/guohub8080/music12/go/v6/interval"
	note "github.com/guohub8080/music12/go/v6/note"
)

func dispatchNote(verb string, args []string) error {
	switch verb {
	case "create":
		return runNoteCreate(args)
	case "from-key":
		return runNoteFromKey(args)
	case "move":
		return runNoteMove(args)
	case "gap":
		return runNoteGap(args)
	case "between":
		return runNoteBetween(args)
	case "random":
		return runNoteRandom(args)
	default:
		return fmt.Errorf("未知 note 动词 %q（可用: create from-key move gap between random）", verb)
	}
}

func runNoteCreate(args []string) error {
	flags := newFlagSet("note create")
	step := flags.String("step", "C", "音名（C D E F G A B）")
	alter := flags.Int("alter", 0, "升降号（1=升 -1=降）")
	octave := flags.Int("octave", 4, "逻辑八度")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：note create C#4（单 token）或 note create C 1 4（三段）。
	if flags.NArg() == 1 {
		parsedStep, parsedAlter, parsedOctave, ok := parseNoteToken(flags.Arg(0))
		if !ok {
			return fmt.Errorf("无法解析音符 %q（期望 C / C#4 / Db3 形式）", flags.Arg(0))
		}
		*step, *alter, *octave = parsedStep, parsedAlter, parsedOctave
	} else if flags.NArg() >= 3 {
		if err := positionalString(flags, 0, step); err != nil {
			return err
		}
		if err := positionalInt(flags, 1, alter); err != nil {
			return err
		}
		if err := positionalInt(flags, 2, octave); err != nil {
			return err
		}
	}
	createdNote, err := note.NewNote(*step, *alter, *octave)
	if err != nil {
		return err
	}
	return writeJSON(noteToMap(createdNote))
}

func runNoteFromKey(args []string) error {
	flags := newFlagSet("note from-key")
	pianoKeyId := flags.Int("id", -1, "pianoKeyId (0-11)")
	octave := flags.Int("octave", 4, "逻辑八度")
	complexIncluded := flags.Bool("complex", false, "包含复杂拼法（双升双降等）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：note from-key 1
	if err := positionalInt(flags, 0, pianoKeyId); err != nil {
		return err
	}
	if *pianoKeyId < 0 || *pianoKeyId > 11 {
		return fmt.Errorf("--id 需要 0-11 的 pianoKeyId")
	}
	octaveValue := *octave
	spellings, err := note.GetNoteByPianoKeyId(*pianoKeyId, &note.ByPianoKeyIdConfig{
		Octave:            &octaveValue,
		IsComplexIncluded: *complexIncluded,
	})
	if err != nil {
		return err
	}
	spellMaps := make([]map[string]any, 0, len(spellings))
	for _, spelling := range spellings {
		spellMaps = append(spellMaps, noteToMap(spelling))
	}
	return writeJSON(map[string]any{
		"pianoKeyId": *pianoKeyId,
		"spellings":  spellMaps,
	})
}

func runNoteMove(args []string) error {
	flags := newFlagSet("note move")
	step := flags.String("step", "C", "音名")
	alter := flags.Int("alter", 0, "升降号")
	octave := flags.Int("octave", 4, "逻辑八度")
	move := flags.Int("move", 0, "半音移动数（正=上行，负=下行）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：note move C4 3（token + 半音数）
	if flags.NArg() >= 1 {
		parsedStep, parsedAlter, parsedOctave, ok := parseNoteToken(flags.Arg(0))
		if !ok {
			return fmt.Errorf("无法解析音符 %q（期望 C / C#4 / Db3 形式）", flags.Arg(0))
		}
		*step, *alter, *octave = parsedStep, parsedAlter, parsedOctave
	}
	if err := positionalInt(flags, 1, move); err != nil {
		return err
	}
	originNote, err := note.NewNote(*step, *alter, *octave)
	if err != nil {
		return err
	}
	movedPitch := originNote.PitchValue() + *move
	movedPianoKeyId := ((movedPitch % 12) + 12) % 12
	movedOctave := (movedPitch - movedPianoKeyId) / 12
	octaveValue := movedOctave
	spellings, err := note.GetNoteByPianoKeyId(movedPianoKeyId, &note.ByPianoKeyIdConfig{Octave: &octaveValue})
	if err != nil {
		return err
	}
	spellMaps := make([]map[string]any, 0, len(spellings))
	for _, spelling := range spellings {
		spellMaps = append(spellMaps, noteToMap(spelling))
	}
	return writeJSON(map[string]any{
		"originPitchValue": originNote.PitchValue(),
		"movedPitchValue":  movedPitch,
		"movedPianoKeyId":  movedPianoKeyId,
		"movedOctave":      movedOctave,
		"spellings":        spellMaps,
	})
}

func runNoteGap(args []string) error {
	flags := newFlagSet("note gap")
	basePianoKeyId := flags.Int("base", 0, "起点 pianoKeyId")
	targetPianoKeyId := flags.Int("target", 0, "终点 pianoKeyId")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：note gap 0 4
	if err := positionalInt(flags, 0, basePianoKeyId); err != nil {
		return err
	}
	if err := positionalInt(flags, 1, targetPianoKeyId); err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"basePianoKeyId":   *basePianoKeyId,
		"targetPianoKeyId": *targetPianoKeyId,
		"upwardGap":        note.GetUpwardPianoKeyGap(*basePianoKeyId, *targetPianoKeyId),
	})
}

func runNoteBetween(args []string) error {
	flags := newFlagSet("note between")
	firstStep := flags.String("step1", "C", "第一个音的音名")
	firstAlter := flags.Int("alter1", 0, "第一个音的升降号")
	firstOctave := flags.Int("octave1", 4, "第一个音的逻辑八度")
	secondStep := flags.String("step2", "C", "第二个音的音名")
	secondAlter := flags.Int("alter2", 0, "第二个音的升降号")
	secondOctave := flags.Int("octave2", 4, "第二个音的逻辑八度")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：note between C4 G4（两个音符 token）
	if flags.NArg() >= 1 {
		parsedStep, parsedAlter, parsedOctave, ok := parseNoteToken(flags.Arg(0))
		if !ok {
			return fmt.Errorf("无法解析第一个音符 %q", flags.Arg(0))
		}
		*firstStep, *firstAlter, *firstOctave = parsedStep, parsedAlter, parsedOctave
	}
	if flags.NArg() >= 2 {
		parsedStep, parsedAlter, parsedOctave, ok := parseNoteToken(flags.Arg(1))
		if !ok {
			return fmt.Errorf("无法解析第二个音符 %q", flags.Arg(1))
		}
		*secondStep, *secondAlter, *secondOctave = parsedStep, parsedAlter, parsedOctave
	}
	firstNote, err := factory.GetNote(*firstStep, *firstAlter, *firstOctave)
	if err != nil {
		return err
	}
	secondNote, err := factory.GetNote(*secondStep, *secondAlter, *secondOctave)
	if err != nil {
		return err
	}
	comparedInterval, compareErr := interval.GetIntervalByComparingNotes(firstNote, secondNote)
	if compareErr != nil {
		return compareErr
	}
	return writeJSON(map[string]any{
		"from":          noteToMap(firstNote),
		"to":            noteToMap(secondNote),
		"semitoneDelta": secondNote.PitchValue() - firstNote.PitchValue(),
		"interval":      intervalToMap(comparedInterval),
	})
}

func runNoteRandom(args []string) error {
	flags := newFlagSet("note random")
	kind := flags.String("kind", "normal", "normal | white | black | casual")
	octave := flags.Int("octave", 4, "固定逻辑八度（与 --octaves 二选一）")
	octavesRaw := flags.String("octaves", "", "八度候选列表（如 3,4,5）")
	complexIncluded := flags.Bool("complex", false, "包含复杂拼法（即 isNormal=false）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：note random black
	if err := positionalString(flags, 0, kind); err != nil {
		return err
	}
	var octaveChoice *note.OctaveChoice
	if *octavesRaw != "" {
		octaveList, err := parseIntList(*octavesRaw)
		if err != nil {
			return err
		}
		octaveChoice = &note.OctaveChoice{List: octaveList}
	} else {
		octaveChoice = &note.OctaveChoice{Value: *octave}
	}
	isNormal := !*complexIncluded
	config := &note.RandomNoteConfig{Octave: octaveChoice, IsNormal: &isNormal}
	randomSource := note.NewDefaultRng()
	var randomNote *note.Note
	var err error
	switch *kind {
	case "normal":
		randomNote, err = note.GetNormalRandomNote(randomSource, config)
	case "white":
		randomNote, err = note.GetWhiteRandomNote(randomSource, config)
	case "black":
		randomNote, err = note.GetBlackRandomNote(randomSource, config)
	case "casual":
		randomNote, err = note.GetCasualRandomNote(randomSource, config)
	default:
		return fmt.Errorf("未知 --kind %q（可用: normal white black casual）", *kind)
	}
	if err != nil {
		return err
	}
	return writeJSON(noteToMap(randomNote))
}
