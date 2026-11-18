package main

// cmd_interval.go —— interval 域：create / from-semitone / slide / degree / pure
import (
	"fmt"
	"strings"

	interval "github.com/guohub8080/music12/go/v5/interval"
)

func dispatchInterval(verb string, args []string) error {
	switch verb {
	case "create":
		return runIntervalCreate(args)
	case "from-semitone":
		return runIntervalFromSemitone(args)
	case "slide":
		return runIntervalSlide(args)
	case "degree":
		return runIntervalDegree(args)
	case "pure":
		return runIntervalPure(args)
	default:
		return fmt.Errorf("未知 interval 动词 %q（可用: create from-semitone slide degree pure）", verb)
	}
}

func runIntervalCreate(args []string) error {
	flags := newFlagSet("interval create")
	intervalType := flags.String("type", "maj", "音程类型（P maj min dim aug dim- aug+ …）")
	intervalNum := flags.Int("num", 3, "音程度数（≥1）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：interval create maj 3
	if err := positionalString(flags, 0, intervalType); err != nil {
		return err
	}
	if err := positionalInt(flags, 1, intervalNum); err != nil {
		return err
	}
	createdInterval, err := interval.NewInterval(*intervalType, *intervalNum)
	if err != nil {
		return err
	}
	return writeJSON(intervalToMap(createdInterval))
}

func runIntervalFromSemitone(args []string) error {
	flags := newFlagSet("interval from-semitone")
	semitoneGap := flags.Int("semitone", 0, "半音数（负值 = 下行）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：interval from-semitone 4（负数需 interval from-semitone -- -4）
	if err := positionalInt(flags, 0, semitoneGap); err != nil {
		return err
	}
	candidates, candidateErr := interval.GetIntervalBySemitoneGap(*semitoneGap)
	if candidateErr != nil {
		return candidateErr
	}
	candidateMaps := make([]map[string]any, 0, len(candidates))
	for _, candidate := range candidates {
		candidateMaps = append(candidateMaps, intervalToMap(candidate))
	}
	return writeJSON(map[string]any{
		"semitoneGap": *semitoneGap,
		"descending":  *semitoneGap < 0,
		"candidates":  candidateMaps,
	})
}

func runIntervalSlide(args []string) error {
	flags := newFlagSet("interval slide")
	intervalType := flags.String("type", "maj", "当前音程类型")
	move := flags.Int("move", 1, "滑动步数（正 = 增大）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 家族自动判定：145 度用 dim-/dim/p/aug/aug+，2367 度用 min/maj。
	// p 只属于 145 家族；min/maj 只属于 2367；其余 token 两族通用，默认走 2367。
	// 位置参数：interval slide maj 1
	if err := positionalString(flags, 0, intervalType); err != nil {
		return err
	}
	if err := positionalInt(flags, 1, move); err != nil {
		return err
	}
	belongsTo145Only := strings.EqualFold(*intervalType, "p")
	family := "2367"
	var slidType string
	var err error
	if belongsTo145Only {
		family = "145"
		slidType, err = interval.IntervalSlide145(*intervalType, *move)
	} else {
		slidType, err = interval.IntervalSlide2367(*intervalType, *move)
	}
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"family":    family,
		"fromType":  *intervalType,
		"toType":    slidType,
		"moveSteps": *move,
	})
}

func runIntervalDegree(args []string) error {
	flags := newFlagSet("interval degree")
	fromStep := flags.String("from", "C", "低音音名")
	toStep := flags.String("to", "E", "高音音名")
	descending := flags.Bool("descending", false, "按下行计算")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：interval degree C E
	if err := positionalString(flags, 0, fromStep); err != nil {
		return err
	}
	if err := positionalString(flags, 1, toStep); err != nil {
		return err
	}
	degree, err := interval.GetIntervalDegreeByStep(*fromStep, *toStep, !*descending)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"from":      *fromStep,
		"to":        *toStep,
		"degree":    degree,
		"direction": map[bool]string{true: "descending", false: "ascending"}[*descending],
	})
}

func runIntervalPure(args []string) error {
	flags := newFlagSet("interval pure")
	intervalNum := flags.Int("num", 5, "度数（八度内 1-7）")
	if err := parseFlexible(flags, args); err != nil {
		return err
	}
	// 位置参数：interval pure 5
	if err := positionalInt(flags, 0, intervalNum); err != nil {
		return err
	}
	isPure, err := interval.IsPureInterval(*intervalNum)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{
		"num":    *intervalNum,
		"isPure": isPure,
	})
}
