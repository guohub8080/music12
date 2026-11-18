package main

// qa_test.go —— skill 自然问题验收题库。
// 每条用例 = 一个真实乐理问题 + 最自然的 CLI 敲法 + 乐理正确答案断言。
// 目的：防止「功能存在但敲法反直觉/答案错误」——位置参数形态在这里锁死。
import (
	"encoding/json"
	"fmt"
	"testing"
)

// qaCase 一条自然问题用例。
type qaCase struct {
	question string                           // 用户会怎么问
	argv     []string                         // 最自然的敲法（主输入走位置参数）
	check    func(*testing.T, map[string]any) // 对 JSON 输出的断言
}

// dispatchAll 镜像 main() 的派发（不含 version/help/usage 路径）。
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

// num 取 JSON 数值字段（json 解码后为 float64）。
func num(decoded map[string]any, key string) float64 {
	value, ok := decoded[key].(float64)
	if !ok {
		return -1
	}
	return value
}

// str 取 JSON 字符串字段。
func str(decoded map[string]any, key string) string {
	value, _ := decoded[key].(string)
	return value
}

// obj 取嵌套对象字段。
func obj(decoded map[string]any, key string) map[string]any {
	value, _ := decoded[key].(map[string]any)
	return value
}

// arr 取嵌套数组字段。
func arr(decoded map[string]any, key string) []any {
	value, _ := decoded[key].([]any)
	return value
}

// ints 断言数值数组字段等于期望。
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
			if num(out, "pianoKeyId") != 0 || num(out, "pitchValue") != 48 {
				t.Fatalf("C4 应为 pianoKeyId 0 / pitchValue 48，得到 %v/%v", out["pianoKeyId"], out["pitchValue"])
			}
			if str(out, "artName") != "C" {
				t.Fatalf("artName 应为 C，得到 %q", str(out, "artName"))
			}
		},
	},
	{
		question: "降号拼法的 3 号键（Eb）能创建吗？",
		argv:     []string{"note", "create", "Eb3"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "pianoKeyId") != 3 || num(out, "pitchValue") != 39 {
				t.Fatalf("Eb3 应为 pianoKeyId 3 / pitchValue 39，得到 %v/%v", out["pianoKeyId"], out["pitchValue"])
			}
		},
	},
	{
		question: "1 号黑键有哪些拼法？",
		argv:     []string{"note", "from-key", "1"},
		check: func(t *testing.T, out map[string]any) {
			spellings := arr(out, "spellings")
			if len(spellings) < 2 {
				t.Fatalf("1 号键应有 C#/Db 双拼法，得到 %d 条", len(spellings))
			}
		},
	},
	{
		question: "C4 上行 3 个半音是什么音？",
		argv:     []string{"note", "move", "C4", "3"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "movedPianoKeyId") != 3 || num(out, "movedPitchValue") != 51 {
				t.Fatalf("C4+3 应为键 3 / pitch 51，得到 %v/%v", out["movedPianoKeyId"], out["movedPitchValue"])
			}
		},
	},
	{
		question: "0 号键到 4 号键向上几步？",
		argv:     []string{"note", "gap", "0", "4"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "upwardGap") != 4 {
				t.Fatalf("上行间隔应为 4，得到 %v", out["upwardGap"])
			}
		},
	},
	{
		question: "C4 到 G4 是什么音程？",
		argv:     []string{"note", "between", "C4", "G4"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "semitoneDelta") != 7 {
				t.Fatalf("半音差应为 7，得到 %v", out["semitoneDelta"])
			}
			musicInterval := obj(out, "interval")
			if num(musicInterval, "num") != 5 || str(musicInterval, "type") != "p" {
				t.Fatalf("应为纯五度，得到 %v 度 %v", musicInterval["num"], musicInterval["type"])
			}
		},
	},
	{
		question: "给我一个随机黑键",
		argv:     []string{"note", "random", "black"},
		check: func(t *testing.T, out map[string]any) {
			if out["isBlack"] != true {
				t.Fatalf("黑键随机应 isBlack=true，得到 %v", out["isBlack"])
			}
		},
	},
	{
		question: "大三度跨几个半音？",
		argv:     []string{"interval", "create", "maj", "3"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "semitoneGapWithinOctave") != 4 {
				t.Fatalf("大三度应跨 4 半音，得到 %v", out["semitoneGapWithinOctave"])
			}
		},
	},
	{
		question: "4 个半音是什么音程？",
		argv:     []string{"interval", "from-semitone", "4"},
		check: func(t *testing.T, out map[string]any) {
			candidates := arr(out, "candidates")
			if len(candidates) == 0 {
				t.Fatalf("4 半音应有音程读法")
			}
			first := candidates[0].(map[string]any)
			if str(first, "type") != "maj" || num(first, "num") != 3 {
				t.Fatalf("4 半音应为大三度，得到 %v %v", first["type"], first["num"])
			}
		},
	},
	{
		question: "大三度增响一度变成什么？",
		argv:     []string{"interval", "slide", "maj", "1"},
		check: func(t *testing.T, out map[string]any) {
			if str(out, "toType") != "aug" {
				t.Fatalf("maj+1 应为 aug，得到 %q", str(out, "toType"))
			}
		},
	},
	{
		question: "C 到 E 是几度？",
		argv:     []string{"interval", "degree", "C", "E"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "degree") != 3 {
				t.Fatalf("C→E 应为 3 度，得到 %v", out["degree"])
			}
		},
	},
	{
		question: "五度是纯音程吗？",
		argv:     []string{"interval", "pure", "5"},
		check: func(t *testing.T, out map[string]any) {
			if out["isPure"] != true {
				t.Fatalf("五度应为纯音程，得到 %v", out["isPure"])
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
				reading := item.(map[string]any)
				seen[str(reading, "formulaId")] = true
			}
			if !seen["min7"] || !seen["maj3add6"] {
				t.Fatalf("应含 min7 与 maj3add6 等和弦读法，得到 %v", seen)
			}
		},
	},
	{
		question: "我按了 0,4,10,14，相对 dom7 省略了什么？",
		argv:     []string{"chord", "transform", "0", "dom7", "0,4,10,14"},
		check: func(t *testing.T, out map[string]any) {
			transform := obj(out, "transform")
			omitList := arr(transform, "Omit")
			if len(omitList) != 1 || omitList[0].(float64) != 5 {
				t.Fatalf("应省略五度 Omit=[5]，得到 %v", omitList)
			}
		},
	},
	{
		question: "有哪些挂留和弦？",
		argv:     []string{"chord", "formulas", "sus"},
		check: func(t *testing.T, out map[string]any) {
			formulas := arr(out, "formulas")
			if len(formulas) < 5 {
				t.Fatalf("sus 族应至少 5 条，得到 %d", len(formulas))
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
			if len(readings) == 0 {
				t.Fatalf("5 级七和弦应有读法")
			}
			reading := readings[0].(map[string]any)
			if str(reading, "formulaId") != "dom7" {
				t.Fatalf("G 大调 5 级七和弦应为 dom7，得到 %q", str(reading, "formulaId"))
			}
		},
	},
	{
		question: "C 大调每一级的三和弦叫什么？",
		argv:     []string{"scale", "all-chords", "0", "NATURAL_MAJOR"},
		check: func(t *testing.T, out map[string]any) {
			degrees := arr(out, "degrees")
			if len(degrees) != 7 {
				t.Fatalf("应 7 个级，得到 %d", len(degrees))
			}
			firstNames := degrees[0].(map[string]any)["chordNames"].([]any)
			if len(firstNames) == 0 || firstNames[0] != "Cmaj3" {
				t.Fatalf("1 级和弦应含 Cmaj3，得到 %v", firstNames)
			}
		},
	},
	{
		question: "0,2,4,5,7,9,11 这组键是什么调？",
		argv:     []string{"find-scale", "0,2,4,5,7,9,11"},
		check: func(t *testing.T, out map[string]any) {
			readings := arr(out, "readings")
			if len(readings) == 0 {
				t.Fatalf("大调键集应有读法")
			}
			first := readings[0].(map[string]any)
			entry := obj(first, "entry")
			if num(entry, "RootPianoKeyId") != 0 {
				t.Fatalf("首选读法根音应为 0，得到 %v", entry["RootPianoKeyId"])
			}
		},
	},
	{
		question: "E4 在 C 大调里是几级？",
		argv:     []string{"scale", "degree-of", "4", "0", "NATURAL_MAJOR"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "degree") != 3 {
				t.Fatalf("E 应为 3 级，得到 %v", out["degree"])
			}
		},
	},
	{
		question: "第 1 级是 0、第 3 级是 4 的调有哪些？",
		argv:     []string{"scale", "by-degrees", "1=0,3=4"},
		check: func(t *testing.T, out map[string]any) {
			matches := arr(out, "matches")
			if len(matches) == 0 {
				t.Fatalf("约束应有命中")
			}
		},
	},
	{
		question: "C 大调第 7 级音是什么？",
		argv:     []string{"scale", "note-by-degree", "0", "NATURAL_MAJOR", "7"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "pianoKeyId") != 11 {
				t.Fatalf("C 大调 7 级应为 B（键 11），得到 %v", out["pianoKeyId"])
			}
		},
	},
	{
		question: "A 小调的调号是什么？",
		argv:     []string{"keysig", "note", "A"},
		check: func(t *testing.T, out map[string]any) {
			entries := arr(out, "entries")
			if len(entries) == 0 {
				t.Fatalf("A 音应有调号记录")
			}
		},
	},
	{
		question: "三个升号落在哪些音上？",
		argv:     []string{"keysig", "alters", "3"},
		check: func(t *testing.T, out map[string]any) {
			steps := arr(out, "alterSteps")
			if len(steps) != 3 || steps[0].(string) != "F" || steps[2].(string) != "G" {
				t.Fatalf("3 升号应为 F C G，得到 %v", steps)
			}
		},
	},
	{
		question: "负数裸写：keysig scale -2 还能用吗？",
		argv:     []string{"keysig", "scale", "-2"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "staveAlters") != -2 {
				t.Fatalf("裸负数应为 -2，得到 %v", out["staveAlters"])
			}
		},
	},
	{
		question: "旗标等号形式传负数：--alters=-2？",
		argv:     []string{"keysig", "scale", "--alters=-2"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "staveAlters") != -2 {
				t.Fatalf("等号旗标应为 -2，得到 %v", out["staveAlters"])
			}
		},
	},
	{
		question: "note move 吃负数步数？",
		argv:     []string{"note", "move", "C4", "-3"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "movedPianoKeyId") != 9 {
				t.Fatalf("C4 下移 3 半音应为 9 号键，得到 %v", out["movedPianoKeyId"])
			}
		},
	},
	{
		question: "两个降号是什么调？",
		argv:     []string{"keysig", "scale", "--", "-2"},
		check: func(t *testing.T, out map[string]any) {
			entries := arr(out, "entries")
			if len(entries) != 2 {
				t.Fatalf("应返回大小调两条，得到 %d", len(entries))
			}
			majorEntry := entries[0].(map[string]any)
			if str(majorEntry, "RawNoteStep") != "B" || majorEntry["RawNoteAlter"].(float64) != -1 {
				t.Fatalf("2 降号大调应为 Bb，得到 %v%v", majorEntry["RawNoteStep"], majorEntry["RawNoteAlter"])
			}
		},
	},
	{
		question: "E 小调的关系大调是什么？",
		argv:     []string{"keysig", "relative", "E", "--to", "major"},
		check: func(t *testing.T, out map[string]any) {
			tonic := obj(out, "tonic")
			if str(tonic, "Step") != "G" {
				t.Fatalf("E 小调关系大调应为 G，得到 %q", str(tonic, "Step"))
			}
		},
	},
	{
		question: "C♯ 大调的等音调是什么？",
		argv:     []string{"keysig", "enharmonic", "C#"},
		check: func(t *testing.T, out map[string]any) {
			tonic := obj(out, "enharmonic")
			if str(tonic, "Step") != "D" || tonic["Alter"].(float64) != -1 {
				t.Fatalf("C♯ 等音调应为 Db，得到 %v%v", tonic["Step"], tonic["Alter"])
			}
		},
	},
	{
		question: "C 大调的近关系调是哪两个？",
		argv:     []string{"keysig", "neighbors", "C"},
		check: func(t *testing.T, out map[string]any) {
			dominant := obj(out, "dominant")
			if str(dominant, "Step") != "G" {
				t.Fatalf("属方向应为 G，得到 %q", str(dominant, "Step"))
			}
		},
	},
	{
		question: "C 大调到 E 大调在五度圈上差几步？",
		argv:     []string{"keysig", "distance", "C", "E"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "ascending") != 4 {
				t.Fatalf("上行应为 4 步，得到 %v", out["ascending"])
			}
		},
	},
	{
		question: "五度圈第 1 位是什么大调？",
		argv:     []string{"fifth", "1"},
		check: func(t *testing.T, out map[string]any) {
			if str(out, "majorStep") != "G" {
				t.Fatalf("圈位 1 应为 G 大调，得到 %q", str(out, "majorStep"))
			}
		},
	},
	{
		question: "两个升号对应五度圈哪里？",
		argv:     []string{"fifth", "--alter", "2"},
		check: func(t *testing.T, out map[string]any) {
			if str(out, "majorStep") != "D" {
				t.Fatalf("2 升号应为 D 大调，得到 %q", str(out, "majorStep"))
			}
		},
	},
	{
		question: "9 度音程怎么分解成八度加度数？",
		argv:     []string{"radix", "interval", "9"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "octave") != 1 || num(out, "withinOctave") != 2 {
				t.Fatalf("9 度 = 1 八度 + 2 度，得到 %v/%v", out["octave"], out["withinOctave"])
			}
		},
	},
	{
		question: "库里一共有多少和弦公式和调式？",
		argv:     []string{"constants"},
		check: func(t *testing.T, out map[string]any) {
			if num(out, "chordFormulaCount") < 88 || num(out, "scaleModeCount") < 60 {
				t.Fatalf("公式应≥88、调式应≥60，得到 %v/%v", out["chordFormulaCount"], out["scaleModeCount"])
			}
		},
	},
}

// TestSkillQuestionBank 自然问题验收：全部用例过一遍。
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
