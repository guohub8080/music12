package main

// cmd_keysig.go —— keysig 域：note / alters / scale / relative / enharmonic /
// neighbors / distance；以及无动词的 fifth 命令。
import (
	"fmt"
	"strconv"

	fifth "github.com/guohub8080/music12/go/v6/fifth"
	keysig "github.com/guohub8080/music12/go/v6/keysig"
)

func dispatchKeysig(verb string, args []string) error {
	switch verb {
	case "note":
		return runKeysigNote(args)
	case "alters":
		return runKeysigAlters(args)
	case "scale":
		return runKeysigScale(args)
	case "relative":
		return runKeysigRelative(args)
	case "enharmonic":
		return runKeysigEnharmonic(args)
	case "neighbors":
		return runKeysigNeighbors(args)
	case "distance":
		return runKeysigDistance(args)
	default:
		return fmt.Errorf("未知 keysig 动词 %q（可用: note alters scale relative enharmonic neighbors distance）",
			verb)
	}
}

func runKeysigNote(args []string) error {
	flags := newFlagSet("keysig note")
	step := flags.String("step", "C", "主音音名")
	alter := flags.Int("alter", 0, "主音升降号")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：主音 token（如 keysig note C♯，支持 #/b 变音）
	if flags.NArg() >= 1 {
		parsedStep, parsedAlter, _, ok := parseNoteToken(flags.Arg(0))
		if !ok {
			return fmt.Errorf("无法解析主音 %q（期望 C / C♯ / Db 形式）", flags.Arg(0))
		}
		*step, *alter = parsedStep, parsedAlter
	}
	entries, err := keysig.GetStaveAlterByNote(*step, *alter)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"step":    *step,
		"alter":   *alter,
		"entries": entries,
	})
}

func runKeysigAlters(args []string) error {
	flags := newFlagSet("keysig alters")
	alterNumber := flags.Int("num", 0, "调号数（-7..7，正=升号，负=降号）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数优先：music12 keysig alters 1 与 --num 1 等价。
	if flags.NArg() > 0 {
		parsed, err := strconv.Atoi(flags.Arg(0))
		if err != nil {
			return fmt.Errorf("调号数必须是整数，得到 %q", flags.Arg(0))
		}
		*alterNumber = parsed
	}
	steps, err := keysig.GetAlterStepListByNum(*alterNumber)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"num":        *alterNumber,
		"alterSteps": steps,
	})
}

func runKeysigScale(args []string) error {
	flags := newFlagSet("keysig scale")
	staveAlters := flags.Int("alters", 0, "调号数（-7..7）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数优先：music12 keysig scale 1 与 --alters 1 等价。
	if flags.NArg() > 0 {
		parsed, err := strconv.Atoi(flags.Arg(0))
		if err != nil {
			return fmt.Errorf("调号数必须是整数，得到 %q", flags.Arg(0))
		}
		*staveAlters = parsed
	}
	entries, err := keysig.GetScaleByStaveAlters(*staveAlters)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"staveAlters": *staveAlters,
		"entries":     entries,
	})
}

func runKeysigRelative(args []string) error {
	flags := newFlagSet("keysig relative")
	step := flags.String("step", "C", "主音音名")
	alter := flags.Int("alter", 0, "主音升降号")
	target := flags.String("to", "minor", "目标：minor | major")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：主音 token（如 keysig note C♯，支持 #/b 变音）
	if flags.NArg() >= 1 {
		parsedStep, parsedAlter, _, ok := parseNoteToken(flags.Arg(0))
		if !ok {
			return fmt.Errorf("无法解析主音 %q（期望 C / C♯ / Db 形式）", flags.Arg(0))
		}
		*step, *alter = parsedStep, parsedAlter
	}
	var tonic keysig.KeyTonic
	var err error
	if *target == "major" {
		tonic, err = keysig.GetRelativeMajor(*step, *alter)
	} else {
		tonic, err = keysig.GetRelativeMinor(*step, *alter)
	}
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"from":  map[string]any{"step": *step, "alter": *alter},
		"to":    *target,
		"tonic": tonic,
	})
}

func runKeysigEnharmonic(args []string) error {
	flags := newFlagSet("keysig enharmonic")
	step := flags.String("step", "C", "主音音名")
	alter := flags.Int("alter", 1, "主音升降号")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：主音 token（如 keysig note C♯，支持 #/b 变音）
	if flags.NArg() >= 1 {
		parsedStep, parsedAlter, _, ok := parseNoteToken(flags.Arg(0))
		if !ok {
			return fmt.Errorf("无法解析主音 %q（期望 C / C♯ / Db 形式）", flags.Arg(0))
		}
		*step, *alter = parsedStep, parsedAlter
	}
	enharmonicTonic, err := keysig.GetEnharmonicKey(*step, *alter)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"from":       map[string]any{"step": *step, "alter": *alter},
		"enharmonic": enharmonicTonic,
	})
}

func runKeysigNeighbors(args []string) error {
	flags := newFlagSet("keysig neighbors")
	step := flags.String("step", "C", "主音音名")
	alter := flags.Int("alter", 0, "主音升降号")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：主音 token（如 keysig note C♯，支持 #/b 变音）
	if flags.NArg() >= 1 {
		parsedStep, parsedAlter, _, ok := parseNoteToken(flags.Arg(0))
		if !ok {
			return fmt.Errorf("无法解析主音 %q（期望 C / C♯ / Db 形式）", flags.Arg(0))
		}
		*step, *alter = parsedStep, parsedAlter
	}
	neighbors, err := keysig.GetNeighborKeys(*step, *alter)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"from":        map[string]any{"step": *step, "alter": *alter},
		"dominant":    neighbors.Dominant,
		"subdominant": neighbors.Subdominant,
	})
}

func runKeysigDistance(args []string) error {
	flags := newFlagSet("keysig distance")
	fromStep := flags.String("from-step", "C", "起点音名")
	fromAlter := flags.Int("from-alter", 0, "起点升降号")
	toStep := flags.String("to-step", "C", "终点音名")
	toAlter := flags.Int("to-alter", 0, "终点升降号")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：两个主音 token（如 keysig distance C E）
	if flags.NArg() >= 1 {
		parsedStep, parsedAlter, _, ok := parseNoteToken(flags.Arg(0))
		if !ok {
			return fmt.Errorf("无法解析起点 %q", flags.Arg(0))
		}
		*fromStep, *fromAlter = parsedStep, parsedAlter
	}
	if flags.NArg() >= 2 {
		parsedStep, parsedAlter, _, ok := parseNoteToken(flags.Arg(1))
		if !ok {
			return fmt.Errorf("无法解析终点 %q", flags.Arg(1))
		}
		*toStep, *toAlter = parsedStep, parsedAlter
	}
	fromPoint := keysig.KeyPoint{Step: *fromStep, Alter: *fromAlter}
	toPoint := keysig.KeyPoint{Step: *toStep, Alter: *toAlter}
	ascending, err := keysig.GetKeySignatureDistanceWithDirection(fromPoint, toPoint, true)
	if err != nil {
		return err
	}
	descending, err := keysig.GetKeySignatureDistanceWithDirection(fromPoint, toPoint, false)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"from":       map[string]any{"step": *fromStep, "alter": *fromAlter},
		"to":         map[string]any{"step": *toStep, "alter": *toAlter},
		"ascending":  ascending,
		"descending": descending,
	})
}

// runFifth —— 无动词命令：圈位查询与移动。
func runFifth(args []string) error {
	flags := newFlagSet("fifth")
	position := flags.Int("position", -1, "五度圈位置（0-11）")
	alter := flags.Int("alter", -99, "按升降号数定圈位（如 2 = 2 个升号）")
	move := flags.Int("move", 0, "移动步数（正 = 加升号方向）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：裸正数 = 五度圈位（如 fifth 1）
	if err := positionalInt(flags, 0, position); err != nil {
		return err
	}
	var circle fifth.CircleOfFifths
	var err error
	if *alter != -99 {
		circle, err = fifth.GetFifthCircleByAlter(*alter)
	} else if *position >= 0 {
		circle = fifth.NewCircleOfFifths(*position)
	} else {
		return fmt.Errorf("需要 --position 或 --alter 之一")
	}
	if err != nil {
		return err
	}
	if *move != 0 {
		circle = circle.Move(*move)
	}
	majorStep, majorStepErr := fifth.GetNormalMajorStep(circle.Location())
	if majorStepErr != nil {
		return majorStepErr
	}
	return writeJSON(map[string]any{
		"location":     circle.Location(),
		"circleNumber": circle.CircleNumber(),
		"base10":       circle.Base10(),
		"majorStep":    majorStep,
		"current":      circle.Current(),
	})
}
