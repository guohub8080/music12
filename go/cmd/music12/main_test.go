package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

// captureOutput 捕获 stdout 用于断言 JSON 结构。
func captureOutput(t *testing.T, run func() error) string {
	t.Helper()
	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("创建管道失败: %v", err)
	}
	os.Stdout = writer
	runErr := run()
	os.Stdout = original
	writer.Close()
	captured, _ := io.ReadAll(reader)
	if runErr != nil {
		t.Fatalf("命令执行失败: %v", runErr)
	}
	return string(captured)
}

func TestNoteCreateC4(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchNote("create", []string{"--step", "C", "--alter", "0", "--octave", "4"})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("note create 输出不是合法 JSON: %v", err)
	}
	if result["pianoKeyId"] != float64(0) {
		t.Errorf("C4 pianoKeyId 应为 0，得到 %v", result["pianoKeyId"])
	}
	if result["pitchValue"] != float64(48) {
		t.Errorf("C4 pitchValue 应为 48（逻辑八度约定 C5=60），得到 %v", result["pitchValue"])
	}
}

func TestNoteFromKeyDoubleSpelling(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchNote("from-key", []string{"--id", "1", "--octave", "4"})
	})
	var result struct {
		Spellings []map[string]any `json:"spellings"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("note from-key 输出不是合法 JSON: %v", err)
	}
	if len(result.Spellings) < 2 {
		t.Errorf("黑键 1 应返回 C♯/D♭ 双拼写，得到 %d 条", len(result.Spellings))
	}
}

func TestNoteMove(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchNote("move", []string{"--step", "C", "--octave", "4", "--move", "3"})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("note move 输出不是合法 JSON: %v", err)
	}
	if result["movedPianoKeyId"] != float64(3) {
		t.Errorf("C4 上移 3 半音应为键 3，得到 %v", result["movedPianoKeyId"])
	}
	if result["movedPitchValue"] != float64(51) {
		t.Errorf("C4 上移 3 半音 pitchValue 应为 51，得到 %v", result["movedPitchValue"])
	}
}

func TestIntervalFromSemitone(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchInterval("from-semitone", []string{"--semitone", "4"})
	})
	var result struct {
		Candidates []map[string]any `json:"candidates"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("interval from-semitone 输出不是合法 JSON: %v", err)
	}
	if len(result.Candidates) == 0 {
		t.Fatal("4 半音应至少返回大三度候选")
	}
	if result.Candidates[0]["type"] != "maj" {
		t.Errorf("4 半音首选应为 maj，得到 %v", result.Candidates[0]["type"])
	}
}

func TestChordCreateDom7Transform(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchChord("create", []string{"--root", "0", "--formula", "dom7", "--set", "#5"})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("chord create 输出不是合法 JSON: %v", err)
	}
	pianoKeyIds, _ := result["pianoKeyIds"].([]any)
	if len(pianoKeyIds) != 4 {
		t.Errorf("dom7#5 应有 4 个音，得到 %v", pianoKeyIds)
	}
	if result["isTransformed"] != true {
		t.Error("set #5 后 isTransformed 应为 true")
	}
}

func TestChordFindEquivalents(t *testing.T) {
	output := captureOutput(t, func() error {
		return runChordFind([]string{"--midi", "60,64,67,69"})
	})
	var result struct {
		Readings []map[string]any `json:"readings"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("chord find 输出不是合法 JSON: %v", err)
	}
	if len(result.Readings) < 2 {
		t.Errorf("C-E-G-A 应返回等和弦并列读法，得到 %d 条", len(result.Readings))
	}
	if !strings.Contains(output, "min7") || !strings.Contains(output, "add6") {
		t.Errorf("读法应含 min7 与 add6 家族，输出: %s", output)
	}
}

func TestChordTransformBuckets(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchChord("transform", []string{"--root", "0", "--formula", "dom7", "--keys", "0,4,10,14"})
	})
	var result struct {
		Transform map[string][]float64 `json:"transform"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("chord transform 输出不是合法 JSON: %v", err)
	}
	if len(result.Transform["Omit"]) != 1 {
		t.Errorf("dom7 去五度应 omit [5]，得到 %v", result.Transform["Omit"])
	}
}

func TestScaleFindMajor(t *testing.T) {
	output := captureOutput(t, func() error {
		return runScaleFind([]string{"--keys", "0,2,4,5,7,9,11", "--modes", "NATURAL_MAJOR"})
	})
	var result struct {
		Readings []map[string]any `json:"readings"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("scale find 输出不是合法 JSON: %v", err)
	}
	if len(result.Readings) == 0 {
		t.Fatal("C 大调键集应至少命中 NATURAL_MAJOR 读法")
	}
}

func TestScaleDegreeOf(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchScale("degree-of", []string{"--key", "4", "--root", "0", "--mode", "NATURAL_MAJOR"})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("scale degree-of 输出不是合法 JSON: %v", err)
	}
	if result["degree"] != float64(3) || result["inScale"] != true {
		t.Errorf("E 在 C 大调应为 3 度，得到 %v", result)
	}
}

func TestKeysigAltersPositionalArg(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchKeysig("alters", []string{"1"})
	})
	var result struct {
		Num        int      `json:"num"`
		AlterSteps []string `json:"alterSteps"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("keysig alters 输出不是合法 JSON: %v", err)
	}
	if result.Num != 1 {
		t.Errorf("位置参数 1 应作为调号数，得到 num=%d", result.Num)
	}
	if len(result.AlterSteps) != 1 || result.AlterSteps[0] != "F" {
		t.Errorf("一个升号应升高 F，得到 %v", result.AlterSteps)
	}
}

func TestKeysigScalePositionalArg(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchKeysig("scale", []string{"1"})
	})
	var result struct {
		StaveAlters int `json:"staveAlters"`
		Entries     []struct {
			RawNoteStep string `json:"RawNoteStep"`
			Mode        string `json:"Mode"`
		} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("keysig scale 输出不是合法 JSON: %v", err)
	}
	if result.StaveAlters != 1 {
		t.Errorf("位置参数 1 应作为调号数，得到 staveAlters=%d", result.StaveAlters)
	}
	if len(result.Entries) != 2 {
		t.Fatalf("应返回大小调两条记录，得到 %d 条", len(result.Entries))
	}
	if result.Entries[0].RawNoteStep != "G" || result.Entries[0].Mode != "major" {
		t.Errorf("一个升号的大调应是 G，得到 %+v", result.Entries[0])
	}
	if result.Entries[1].RawNoteStep != "E" || result.Entries[1].Mode != "minor" {
		t.Errorf("一个升号的小调应是 E，得到 %+v", result.Entries[1])
	}
}

func TestKeysigNeighbors(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchKeysig("neighbors", []string{"--step", "C", "--alter", "0"})
	})
	var result struct {
		Dominant struct {
			Step string `json:"Step"`
		} `json:"dominant"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("keysig neighbors 输出不是合法 JSON: %v", err)
	}
	if result.Dominant.Step != "G" {
		t.Errorf("C 大调属调应为 G，得到 %v", result.Dominant.Step)
	}
}

func TestFifthByAlter(t *testing.T) {
	output := captureOutput(t, func() error {
		return runFifth([]string{"--alter", "2"})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("fifth 输出不是合法 JSON: %v", err)
	}
	if result["majorStep"] != "D" {
		t.Errorf("2 升号大调应为 D，得到 %v", result["majorStep"])
	}
}

func TestRadixInterval(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchRadix("interval", []string{"--num", "9"})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("radix interval 输出不是合法 JSON: %v", err)
	}
	if result["octave"] != float64(1) || result["withinOctave"] != float64(2) {
		t.Errorf("9 度应拆为 1 八度 + 2 度，得到 %v", result)
	}
}

func TestConstantsCounts(t *testing.T) {
	output := captureOutput(t, func() error {
		return runConstants([]string{})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("constants 输出不是合法 JSON: %v", err)
	}
	if result["chordFormulaCount"] != float64(97) {
		t.Errorf("和弦公式应为 97 个，得到 %v", result["chordFormulaCount"])
	}
	if result["scaleModeCount"] != float64(63) {
		t.Errorf("调式应为 63 个，得到 %v", result["scaleModeCount"])
	}
}

func TestParseIntList(t *testing.T) {
	numbers, err := parseIntList("60, 64,67")
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(numbers) != 3 || numbers[0] != 60 || numbers[2] != 67 {
		t.Errorf("解析结果错误: %v", numbers)
	}
	if _, err := parseIntList("60,x"); err == nil {
		t.Error("非法输入应报错")
	}
}

func TestChordInvalidFormula(t *testing.T) {
	err := dispatchChord("create", []string{"--root", "0", "--formula", "no-such-formula"})
	if err == nil {
		t.Error("非法公式应返回错误")
	}
}

func TestUnknownVerb(t *testing.T) {
	if err := dispatchNote("explode", []string{}); err == nil {
		t.Error("未知动词应返回错误")
	}
}
