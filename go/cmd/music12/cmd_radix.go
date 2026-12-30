package main

// cmd_radix.go —— radix 域（base7 / base12 / step / interval）与 constants 命令。
import (
	"fmt"

	chordformula "github.com/guohub8080/music12/go/v6/chordformula"
	radix "github.com/guohub8080/music12/go/v6/radix"
	scalemode "github.com/guohub8080/music12/go/v6/scalemode"
)

func dispatchRadix(verb string, args []string) error {
	switch verb {
	case "base7":
		return runRadixBase(args, 7)
	case "base12":
		return runRadixBase(args, 12)
	case "step":
		return runRadixStep(args)
	case "interval":
		return runRadixInterval(args)
	default:
		return fmt.Errorf("未知 radix 动词 %q（可用: base7 base12 step interval）", verb)
	}
}

func runRadixBase(args []string, radixBase int) error {
	flags := newFlagSet(fmt.Sprintf("radix base%d", radixBase))
	base10Value := flags.Int("value", 0, "十进制值")
	pairRaw := flags.String("pair", "", "数位对 高位,低位（如 1,1）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：十进制值（如 radix base7 5）
	if err := positionalInt(flags, 0, base10Value); err != nil {
		return err
	}
	var value radix.Radix
	if *pairRaw != "" {
		pair, err := parseIntList(*pairRaw)
		if err != nil {
			return err
		}
		value, err = radix.RadixFromArray(pair, radixBase)
		if err != nil {
			return err
		}
	} else {
		value = radix.NewRadix(*base10Value, radixBase)
	}
	circle, position := value.DigitPair()
	return writeJSON(map[string]any{
		"base10":    value.Base10(),
		"radixBase": value.RadixBase(),
		"circle":    circle,
		"position":  position,
	})
}

func runRadixStep(args []string) error {
	flags := newFlagSet("radix step")
	base10Value := flags.Int("value", -1, "十进制值（octave*7+stepId）")
	step := flags.String("step", "", "音名字母（C-B）")
	octave := flags.Int("octave", 0, "八度数（与 --step 连用）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：音符 token（如 radix step C4）或十进制值
	if flags.NArg() >= 1 {
		parsedStep, _, parsedOctave, ok := parseNoteToken(flags.Arg(0))
		if ok {
			*step, *octave = parsedStep, parsedOctave
		} else {
			if err := positionalInt(flags, 0, base10Value); err != nil {
				return err
			}
		}
	}
	var stepRadix radix.StepRadix
	var err error
	if *step != "" {
		if *octave != 0 {
			stepRadix, err = radix.StepRadixFromArrayStep(*octave, *step)
		} else {
			stepRadix, err = radix.NewStepRadixStep(*step)
		}
	} else if *base10Value >= 0 {
		stepRadix = radix.NewStepRadixNum(*base10Value)
	} else {
		return fmt.Errorf("需要 --step（可配 --octave）或 --value 之一")
	}
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"base10": stepRadix.Base10(),
		"step":   stepRadix.Step(),
		"octave": stepRadix.Octave(),
		"stepId": stepRadix.StepId(),
	})
}

func runRadixInterval(args []string) error {
	flags := newFlagSet("radix interval")
	intervalNum := flags.Int("num", 1, "音程数（≥1）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：音程数（如 radix interval 9）
	if err := positionalInt(flags, 0, intervalNum); err != nil {
		return err
	}
	intervalRadix, err := radix.NewIntervalRadix(*intervalNum)
	if err != nil {
		return err
	}
	octave, withinOctave := intervalRadix.DigitPair()
	return writeJSON(map[string]any{
		"intervalNum":  intervalRadix.Base10(),
		"octave":       octave,
		"withinOctave": withinOctave,
	})
}

// runConstants —— 常量表速查（7 音名 + 18 骨架 + 97 公式 + 45 唯一调式 + 63 档案卡）。
func runConstants(args []string) error {
	flags := newFlagSet("constants")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	steps := make([]string, 0, 7)
	for stepIndex := 0; stepIndex < 7; stepIndex++ {
		steps = append(steps, radix.GetStepByIndex(stepIndex))
	}
	skeletonIds := make([]string, 0, len(chordformula.SkeletonIds))
	for _, sk := range chordformula.SkeletonIds {
		skeletonIds = append(skeletonIds, string(sk))
	}
	formulaIds := make([]string, 0, len(chordformula.AllMetaList()))
	for _, formulaMeta := range chordformula.AllMetaList() {
		formulaIds = append(formulaIds, formulaMeta.Id)
	}
	scaleModeIds := scalemode.Ids()
	scaleProfileIds := scalemode.ProfileIds()
	return writeJSON(map[string]any{
		"steps":             steps,
		"skeletonCount":     len(skeletonIds),
		"skeletonIds":       skeletonIds,
		"chordFormulaCount": len(formulaIds),
		"chordFormulaIds":   formulaIds,
		"scaleModeCount":    len(scaleModeIds),
		"scaleModeIds":      scaleModeIds,
		"scaleProfileCount": len(scaleProfileIds),
		"scaleProfileIds":   scaleProfileIds,
	})
}
