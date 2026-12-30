package main

// qa_test.go —— v6.0 skill 自然问题验收题库。
import (
	"encoding/json"
	"fmt"
	"testing"
)

type qaCase struct {
	question string
	argv     []string
	check    func(*testing.T, map[string]any)
}

func dispatchAll(argv []string) error {
	domain := argv[0]
	rest := argv[1:]
	switch domain {
	case "find":
		return runChordFind(rest)
	case "find-scale":
		return runScaleFind(rest)
	case "formulas":
		return runChordFormulas(rest)
	case "modes":
		return runScaleModes(rest)
	case "fifth":
		return runFifth(rest)
	case "constants":
		return runConstants(rest)
	default:
		return dispatchByDomain(domain, rest[0], rest[1:])
	}
}

func dispatchByDomain(domain, verb string, args []string) error {
	switch domain {
	case "note":
		return dispatchNote(verb, args)
	case "interval":
		return dispatchInterval(verb, args)
	case "chord":
		return dispatchChord(verb, args)
	case "scale":
		return dispatchScale(verb, args)
	case "keysig":
		return dispatchKeysig(verb, args)
	case "radix":
		return dispatchRadix(verb, args)
	default:
		return fmt.Errorf("未知命令域 %q", domain)
	}
}

func num(decoded map[string]any, key string) float64 {
	value, ok := decoded[key].(float64)
	if !ok {
		return -1
	}
	return value
}

func str(decoded map[string]any, key string) string {
	value, _ := decoded[key].(string)
	return value
}

func obj(decoded map[string]any, key string) map[string]any {
	value, _ := decoded[key].(map[string]any)
	return value
}

func arr(decoded map[string]any, key string) []any {
	value, _ := decoded[key].([]any)
	return value
}

func ints(t *testing.T, decoded map[string]any, key string, want []int, context string) {
	t.Helper()
	items := arr(decoded, key)
	if len(items) != len(want) {
		t.Fatalf("%s：%s 长度 %d ≠ %d", context, key, len(items), len(want))
	}
	for index, item := range items {
		if item.(float64) != float64(want[index]) {
			t.Fatalf("%s：%s[%d] = %v ≠ %d", context, key, index, item, want[index])
		}
	}
}

var qaBank = []qaCase{
	{
		question: "C4 是哪个琴键、多高的音？",
		argv:     []string{"note", "create", "C4"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "pianoKeyId") != 0 || num(out, "pitchValue") != 48 || str(out, "artName") != "C" {
				t.Fatalf("C4 mismatch: %v", out)
			}
		},
	},
	{
		question: "降号拼法的 3 号键（Eb）能创建吗？",
		argv:     []string{"note", "create", "Eb3"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "pianoKeyId") != 3 || num(out, "pitchValue") != 39 {
				t.Fatalf("Eb3 mismatch: %v", out)
			}
		},
	},
	{
		question: "1 号黑键有哪些拼法？",
		argv:     []string{"note", "from-key", "1"},
		check: func(t *testing.T, out map[string]any) {
			if len(arr(out, "spellings")) < 2 {
				t.Fatalf("1 号键应有 C#/Db 双拼法")
			}
		},
	},
	{
		question: "C4 上行 3 个半音是什么音？",
		argv:     []string{"note", "move", "C4", "3"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "movedPianoKeyId") != 3 || num(out, "movedPitchValue") != 51 {
				t.Fatalf("C4+3 mismatch: %v", out)
			}
		},
	},
	{
		question: "C4 下行 3 个半音是什么音？",
		argv:     []string{"note", "move", "C4", "-3"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "movedPianoKeyId") != 9 {
				t.Fatalf("C4-3 mismatch: %v", out)
			}
		},
	},
	{
		question: "C4 到 G4 是什么音程？",
		argv:     []string{"note", "between", "C4", "G4"},
		check: func(t *testing.T, out map[string]any) {
			iv := obj(out, "interval")
			if num(out, "semitoneDelta") != 7 || num(iv, "num") != 5 || str(iv, "type") != "p" {
				t.Fatalf("C4->G4 mismatch: %v", out)
			}
		},
	},
	{
		question: "大三度跨几个半音？",
		argv:     []string{"interval", "create", "maj", "3"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "semitoneGapWithinOctave") != 4 {
				t.Fatalf("maj3 mismatch: %v", out)
			}
		},
	},
	{
		question: "C 属七和弦有哪些音？",
		argv:     []string{"chord", "create", "0", "dom7"},
		check: func(t *testing.T, out map[string]any) {
			ints(t, out, "pianoKeyIds", []int{0, 4, 7, 10}, "C7")
		},
	},
	{
		question: "60,64,67,69 是什么和弦？",
		argv:     []string{"find", "60,64,67,69"},
		check: func(t *testing.T, out map[string]any) {
			readings := arr(out, "readings")
			seen := map[string]bool{}
			for _, item := range readings {
				r := item.(map[string]any)
				seen[str(r, "formulaId")] = true
			}
			if !seen["min7"] || !seen["maj6"] {
				t.Fatalf("应含 min7 与 maj6 等和弦读法，得到 %v", seen)
			}
		},
	},
	{
		question: "解析 C7(b9,#11,omit5) 符号",
		argv:     []string{"chord", "parse", "C7(b9,#11,omit5)"},
		check: func(t *testing.T, out map[string]any) {
			if str(out, "kind") != "chord" || str(out, "skeletonId") != "dom7" {
				t.Fatalf("parse mismatch: %v", out)
			}
		},
	},
	{
		question: "把 Cmaj13#11 简化到第 2 档骨架",
		argv:     []string{"chord", "simplify", "--root", "0", "--formula", "maj13#11", "--level", "2"},
		check: func(t *testing.T, out map[string]any) {
			if str(out, "formatted") != "Cmaj7" {
				t.Fatalf("simplify mismatch: %v", out)
			}
		},
	},
	{
		question: "F 小三和弦第三层五线谱怎么拼写？",
		argv:     []string{"chord", "spellings", "5", "min3"},
		check: func(t *testing.T, out map[string]any) {
			pref := obj(out, "preferred")
			if str(pref, "rootStep") != "F" || num(pref, "alterSum") != -1 {
				t.Fatalf("Fm spelling mismatch: %v", pref)
			}
		},
	},
	{
		question: "C 和 E 共同属于哪些三和弦？",
		argv:     []string{"chord", "notes-in", "C,E", "--formulas", "maj3,min3"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "count") < 2 {
				t.Fatalf("notes-in C,E count = %v", out["count"])
			}
		},
	},
	{
		question: "带权强力和弦 C5 (60, 67) 识别",
		argv:     []string{"chord", "find-weighted", "60:1,67:1", "--top-k", "1"},
		check: func(t *testing.T, out map[string]any) {
			cands := arr(out, "candidates")
			if len(cands) == 0 || str(cands[0].(map[string]any), "formulaId") != "power5" {
				t.Fatalf("find-weighted C5 mismatch: %v", out)
			}
		},
	},
	{
		question: "G 大调有哪些音？",
		argv:     []string{"scale", "create", "7", "NATURAL_MAJOR"},
		check: func(t *testing.T, out map[string]any) {
			ints(t, out, "pianoKeyIds", []int{7, 9, 11, 0, 2, 4, 6}, "G 大调")
		},
	},
	{
		question: "G 大调 5 级七和弦是什么？",
		argv:     []string{"scale", "degree-chord", "7", "NATURAL_MAJOR", "5", "--seventh"},
		check: func(t *testing.T, out map[string]any) {
			readings := arr(out, "readings")
			if len(readings) == 0 || str(readings[0].(map[string]any), "formulaId") != "dom7" {
				t.Fatalf("G major V7 mismatch: %v", out)
			}
		},
	},
	{
		question: "0,2,4,5,7,9,11 这组键是什么调？",
		argv:     []string{"find-scale", "0,2,4,5,7,9,11"},
		check: func(t *testing.T, out map[string]any) {
			readings := arr(out, "readings")
			if len(readings) == 0 || num(readings[0].(map[string]any), "rootPianoKeyId") != 0 {
				t.Fatalf("find-scale mismatch: %v", out)
			}
		},
	},
	{
		question: "查询中国雅乐羽调式档案卡",
		argv:     []string{"scale", "profiles", "--id", "YA_YUE_YU"},
		check: func(t *testing.T, out map[string]any) {
			if str(out, "CanonicalModeId") != "DORIAN" {
				t.Fatalf("YA_YUE_YU mismatch: %v", out)
			}
		},
	},
	{
		question: "C 音落在哪些自然大小调里（不含 C 为主音）？",
		argv:     []string{"scale", "notes-in", "C", "--scope", "majorMinor"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "count") != 12 {
				t.Fatalf("scale notes-in C count = %v, want 12", out["count"])
			}
		},
	},
	{
		question: "第 1 级是 0、第 3 级是 4 的调有哪些？",
		argv:     []string{"scale", "by-degrees", "1=0,3=4"},
		check: func(t *testing.T, out map[string]any) {
			matches := arr(out, "matches")
			if len(matches) == 0 || num(matches[0].(map[string]any), "rootPianoKeyId") != 0 {
				t.Fatalf("by-degrees mismatch: %v", out)
			}
		},
	},
	{
		question: "三个升号落在哪些音上？",
		argv:     []string{"keysig", "alters", "3"},
		check: func(t *testing.T, out map[string]any) {
			steps := arr(out, "alterSteps")
			if len(steps) != 3 || steps[0].(string) != "F" || steps[2].(string) != "G" {
				t.Fatalf("3 升号 mismatch: %v", steps)
			}
		},
	},
	{
		question: "负数裸写：keysig scale -2 还能用吗？",
		argv:     []string{"keysig", "scale", "-2"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "staveAlters") != -2 {
				t.Fatalf("keysig scale -2 mismatch: %v", out)
			}
		},
	},
	{
		question: "五度圈第 1 位是什么大调？",
		argv:     []string{"fifth", "1"},
		check: func(t *testing.T, out map[string]any) {
			if str(out, "majorStep") != "G" {
				t.Fatalf("fifth 1 mismatch: %v", out)
			}
		},
	},
	{
		question: "库里一共有多少骨架、公式、唯一调式与档案卡？",
		argv:     []string{"constants"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "skeletonCount") != 18 || num(out, "chordFormulaCount") != 97 ||
				num(out, "scaleModeCount") != 45 || num(out, "scaleProfileCount") != 63 {
				t.Fatalf("constants mismatch: %v", out)
			}
		},
	},
}

func TestSkillQuestionBank(t *testing.T) {
	for _, testCase := range qaBank {
		testCase := testCase
		t.Run(testCase.question, func(t *testing.T) {
			output := captureOutput(t, func() error {
				return dispatchAll(testCase.argv)
			})
			decoded := map[string]any{}
			if err := json.Unmarshal([]byte(output), &decoded); err != nil {
				t.Fatalf("%v 输出不是合法 JSON: %v\n输出: %s", testCase.argv, err, output)
			}
			testCase.check(t, decoded)
		})
	}
}
