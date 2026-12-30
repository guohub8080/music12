package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func captureOutput(t *testing.T, run func() error) string {
	t.Helper()
	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("创建管道失败: %v", err)
	}
	done := make(chan []byte, 1)
	go func() {
		data, _ := io.ReadAll(reader)
		done <- data
	}()
	os.Stdout = writer
	runErr := run()
	os.Stdout = original
	writer.Close()
	captured := <-done
	reader.Close()
	if runErr != nil {
		t.Fatalf("命令执行失败: %v", runErr)
	}
	return string(captured)
}

func TestVersionIs600(t *testing.T) {
	if cliVersion != "6.0.0" {
		t.Fatalf("cliVersion = %q, want 6.0.0", cliVersion)
	}
}

func TestNoteCreateC4(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchNote("create", []string{"--step", "C", "--alter", "0", "--octave", "4"})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("note create JSON err: %v", err)
	}
	if result["pianoKeyId"] != float64(0) || result["pitchValue"] != float64(48) {
		t.Errorf("C4 mismatch: %v", result)
	}
}

func TestChordCreateV6Skeleton(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchChord("create", []string{"--root", "0", "--skeleton", "dom7", "--set", "#5,b9", "--spellings"})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("chord create JSON err: %v", err)
	}
	if result["skeletonId"] != "dom7" || result["matchedFormulaId"] != "dom7#5b9" || result["scoreSymbol"] != "7#5b9" {
		t.Errorf("dom7#5b9 mismatch: %v", result)
	}
	if result["hasDecorations"] != true || result["spellings"] == nil {
		t.Errorf("expected decorations and spellings: %v", result)
	}
	// Non-skeleton rejected
	if err := dispatchChord("create", []string{"--root", "0", "--skeleton", "dom13"}); err == nil {
		t.Error("non-skeleton dom13 should fail")
	}
}

func TestChordFindV6BassAndInversion(t *testing.T) {
	output := captureOutput(t, func() error {
		return runChordFind([]string{"--midi", "60,64,67,69"})
	})
	var result struct {
		Readings []map[string]any `json:"readings"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("chord find JSON err: %v", err)
	}
	if len(result.Readings) < 2 {
		t.Fatalf("expected >=2 readings, got %d", len(result.Readings))
	}
	if !strings.Contains(output, "min7") || !strings.Contains(output, "maj6") {
		t.Errorf("expected min7 & maj6, got: %s", output)
	}
	if result.Readings[0]["rootPianoKeyId"] != float64(0) || result.Readings[0]["bassPianoKeyId"] != float64(0) ||
		result.Readings[0]["isRootPosition"] != true || result.Readings[0]["isInversion"] != false {
		t.Errorf("first reading bass/inversion mismatch: %v", result.Readings[0])
	}
	if result.Readings[1]["rootPianoKeyId"] != float64(9) || result.Readings[1]["isRootPosition"] != false || result.Readings[1]["isInversion"] != true {
		t.Errorf("second reading should be inversion: %v", result.Readings[1])
	}
}

func TestChordParseFormatSimplifyDegree(t *testing.T) {
	// parse
	pOut := captureOutput(t, func() error {
		return dispatchChord("parse", []string{"G:maj(6)/5"})
	})
	var parsed map[string]any
	if err := json.Unmarshal([]byte(pOut), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed["dialect"] != "harte" || parsed["skeletonId"] != "maj6" || parsed["bassPianoKeyId"] != float64(2) {
		t.Errorf("parse G:maj(6)/5 = %v", parsed)
	}

	// format
	fOut := captureOutput(t, func() error {
		return dispatchChord("format", []string{"Cmaj7#11", "--quality", "jazz"})
	})
	var formatted map[string]any
	if err := json.Unmarshal([]byte(fOut), &formatted); err != nil {
		t.Fatal(err)
	}
	if formatted["formatted"] != "CΔ7#11" {
		t.Errorf("format = %v, want CΔ7#11", formatted)
	}

	// simplify
	sOut := captureOutput(t, func() error {
		return dispatchChord("simplify", []string{"--root", "0", "--formula", "maj13#11", "--level", "2"})
	})
	var simp map[string]any
	if err := json.Unmarshal([]byte(sOut), &simp); err != nil {
		t.Fatal(err)
	}
	if simp["formatted"] != "Cmaj7" {
		t.Errorf("simplify L2 = %v", simp)
	}

	// degree
	dOut := captureOutput(t, func() error {
		return dispatchChord("degree", []string{"G7/B", "--tonic", "0", "--mode", "major", "--system", "roman"})
	})
	var deg map[string]any
	if err := json.Unmarshal([]byte(dOut), &deg); err != nil {
		t.Fatal(err)
	}
	if deg["degree"] != "V7/7" {
		t.Errorf("degree = %v, want V7/7", deg)
	}
}

func TestChordSpellingsNotesInAndChroma(t *testing.T) {
	// spellings
	spOut := captureOutput(t, func() error {
		return dispatchChord("spellings", []string{"5", "min3"})
	})
	if !strings.Contains(spOut, `"rootStep": "F"`) {
		t.Errorf("Fm spelling output unexpected: %s", spOut)
	}

	// notes-in
	niOut := captureOutput(t, func() error {
		return dispatchChord("notes-in", []string{"C,E", "--formulas", "maj3,min3"})
	})
	var niRes map[string]any
	if err := json.Unmarshal([]byte(niOut), &niRes); err != nil {
		t.Fatal(err)
	}
	if niRes["count"].(float64) < 2 {
		t.Errorf("chord notes-in C,E count = %v", niRes["count"])
	}

	// chroma
	chOut := captureOutput(t, func() error {
		return dispatchChord("chroma", []string{"1,0,0,0,1,0,0,1,0,0,0,0", "--top-k", "1"})
	})
	if !strings.Contains(chOut, `"formulaId": "maj3"`) {
		t.Errorf("chroma output unexpected: %s", chOut)
	}

	// find-weighted
	fwOut := captureOutput(t, func() error {
		return dispatchChord("find-weighted", []string{"60:1,67:1", "--top-k", "1"})
	})
	if !strings.Contains(fwOut, `"formulaId": "power5"`) {
		t.Errorf("find-weighted power5 unexpected: %s", fwOut)
	}
}

func TestScaleV6ProfilesSpellingsAndNotesIn(t *testing.T) {
	// profiles
	pOut := captureOutput(t, func() error {
		return dispatchScale("profiles", []string{"--id", "YA_YUE_YU"})
	})
	if !strings.Contains(pOut, `"CanonicalModeId": "DORIAN"`) || !strings.Contains(pOut, `"passing"`) {
		t.Errorf("scale profiles YA_YUE_YU unexpected: %s", pOut)
	}

	// spellings
	spOut := captureOutput(t, func() error {
		return dispatchScale("spellings", []string{"1", "NATURAL_MAJOR"})
	})
	if !strings.Contains(spOut, `"rootStep": "D"`) || !strings.Contains(spOut, `"keySignature": -5`) {
		t.Errorf("scale spellings Db unexpected: %s", spOut)
	}

	// notes-in with 7-tier scope
	niOut := captureOutput(t, func() error {
		return dispatchScale("notes-in", []string{"C", "--scope", "majorMinor"})
	})
	var niRes map[string]any
	if err := json.Unmarshal([]byte(niOut), &niRes); err != nil {
		t.Fatal(err)
	}
	if niRes["count"] != float64(12) {
		t.Errorf("scale notes-in C (majorMinor) count = %v, want 12", niRes["count"])
	}
}

func TestConstantsCountsV6(t *testing.T) {
	output := captureOutput(t, func() error {
		return runConstants([]string{})
	})
	var result map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("constants JSON err: %v", err)
	}
	if result["skeletonCount"] != float64(18) ||
		result["chordFormulaCount"] != float64(97) ||
		result["scaleModeCount"] != float64(45) ||
		result["scaleProfileCount"] != float64(63) {
		t.Errorf("constants counts mismatch: skel=%v formula=%v mode=%v profile=%v",
			result["skeletonCount"], result["chordFormulaCount"], result["scaleModeCount"], result["scaleProfileCount"])
	}
}

func TestKeysigAndRadixBasics(t *testing.T) {
	output := captureOutput(t, func() error {
		return dispatchKeysig("alters", []string{"1"})
	})
	if !strings.Contains(output, `"F"`) {
		t.Errorf("keysig alters 1: %s", output)
	}
	rOut := captureOutput(t, func() error {
		return dispatchRadix("interval", []string{"9"})
	})
	if !strings.Contains(rOut, `"withinOctave": 2`) {
		t.Errorf("radix interval 9: %s", rOut)
	}
	if err := dispatchNote("explode", []string{}); err == nil {
		t.Error("未知动词应返回错误")
	}
}
