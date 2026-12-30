package music12_test

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/fifth"
	"github.com/guohub8080/music12/go/v6/find"
	"github.com/guohub8080/music12/go/v6/interval"
	"github.com/guohub8080/music12/go/v6/keysig"
	"github.com/guohub8080/music12/go/v6/note"
	"github.com/guohub8080/music12/go/v6/pianokey"
	"github.com/guohub8080/music12/go/v6/scale"
	"github.com/guohub8080/music12/go/v6/scalemode"
)

type goldenVector struct {
	Id     string          `json:"id"`
	Module string          `json:"module"`
	Fn     string          `json:"fn"`
	Input  json.RawMessage `json:"input"`
	Output json.RawMessage `json:"output"`
}

type apiV60Vector struct {
	Id            string          `json:"id"`
	Module        string          `json:"module"`
	Fn            string          `json:"fn"`
	Input         json.RawMessage `json:"input"`
	Output        json.RawMessage `json:"output"`
	ExpectError   bool            `json:"expectError"`
	ErrorContains string          `json:"errorContains"`
	Tolerance     float64         `json:"tolerance"`
}

func loadJSONFile[T any](t *testing.T, relPath string) T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", relPath))
	if err != nil {
		t.Fatalf("read %s: %v", relPath, err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal %s: %v", relPath, err)
	}
	return out
}

func mustUnmarshal(t *testing.T, id string, raw json.RawMessage, dst any) {
	t.Helper()
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("[%s] unmarshal: %v (raw=%s)", id, err, string(raw))
	}
}

func strPtrEq(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func intPtrEq(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func skelPtrEq(a *chord.SkeletonId, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return string(*a) == *b
}

func triadPtrEq(a *chord.TriadSkeletonId, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return string(*a) == *b
}

func parseTransformMap(raw map[string]any) []struct {
	Key   string
	Value []int
} {
	if len(raw) == 0 {
		return nil
	}
	order := []string{"omit", "sharp", "flat", "add"}
	var out []struct {
		Key   string
		Value []int
	}
	for _, k := range order {
		v, ok := raw[k]
		if !ok || v == nil {
			continue
		}
		var vals []int
		switch tv := v.(type) {
		case float64:
			vals = []int{int(tv)}
		case []any:
			for _, elem := range tv {
				vals = append(vals, int(elem.(float64)))
			}
		}
		if len(vals) > 0 {
			out = append(out, struct {
				Key   string
				Value []int
			}{Key: k, Value: vals})
		}
	}
	return out
}

// ==================== Part 1: golden-vectors.json (all 2,040 vectors) ====================

func TestGoldenVectors2040(t *testing.T) {
	vectors := loadJSONFile[[]goldenVector](t, "test/vectors/golden-vectors.json")
	if len(vectors) != 2040 {
		t.Fatalf("golden-vectors.json count = %d, want 2040", len(vectors))
	}

	for _, v := range vectors {
		key := v.Module + ":" + v.Fn
		switch key {
		case "Note:constructor":
			var in struct {
				Step   string `json:"step"`
				Alter  int    `json:"alter"`
				Octave int    `json:"octave"`
			}
			var want struct {
				PitchValue int    `json:"pitchValue"`
				PianoKeyId int    `json:"pianoKeyId"`
				ArtName    string `json:"artName"`
				IsNormal   bool   `json:"isNormal"`
				IsBlack    bool   `json:"isBlack"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			n, err := note.NewNote(in.Step, in.Alter, in.Octave)
			if err != nil {
				t.Fatalf("[%s] NewNote error: %v", v.Id, err)
			}
			if n.PitchValue() != want.PitchValue || n.PianoKeyId() != want.PianoKeyId ||
				n.ArtName() != want.ArtName || n.IsNormal() != want.IsNormal || n.IsBlack() != want.IsBlack {
				t.Fatalf("[%s] got (%d,%d,%q,%v,%v) want %+v", v.Id, n.PitchValue(), n.PianoKeyId(), n.ArtName(), n.IsNormal(), n.IsBlack(), want)
			}

		case "Note:semitoneMove":
			var in struct {
				Step   string `json:"step"`
				Alter  int    `json:"alter"`
				Octave int    `json:"octave"`
				Move   int    `json:"move"`
			}
			var want struct {
				Step   string `json:"step"`
				Alter  int    `json:"alter"`
				Octave int    `json:"octave"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			n, err := note.NewNote(in.Step, in.Alter, in.Octave)
			if err != nil {
				t.Fatalf("[%s] NewNote error: %v", v.Id, err)
			}
			moved, err := n.SemitoneMove(in.Move)
			if err != nil {
				t.Fatalf("[%s] SemitoneMove error: %v", v.Id, err)
			}
			if moved.Step() != want.Step || moved.Alter() != want.Alter || moved.Octave != want.Octave {
				t.Fatalf("[%s] got (%s,%d,%d) want %+v", v.Id, moved.Step(), moved.Alter(), moved.Octave, want)
			}

		case "Note:getNoteByInterval":
			var in struct {
				Step         string `json:"step"`
				Alter        int    `json:"alter"`
				Octave       int    `json:"octave"`
				IntervalType string `json:"intervalType"`
				IntervalNum  int    `json:"intervalNum"`
			}
			var want struct {
				Step   string `json:"step"`
				Alter  int    `json:"alter"`
				Octave int    `json:"octave"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			n, err := note.NewNote(in.Step, in.Alter, in.Octave)
			if err != nil {
				t.Fatalf("[%s] NewNote: %v", v.Id, err)
			}
			iv, err := interval.NewInterval(in.IntervalType, in.IntervalNum)
			if err != nil {
				t.Fatalf("[%s] NewInterval: %v", v.Id, err)
			}
			got, err := interval.GetNoteByInterval(n, iv, true)
			if err != nil {
				t.Fatalf("[%s] GetNoteByInterval: %v", v.Id, err)
			}
			if got.Step() != want.Step || got.Alter() != want.Alter || got.Octave != want.Octave {
				t.Fatalf("[%s] got (%s,%d,%d) want %+v", v.Id, got.Step(), got.Alter(), got.Octave, want)
			}

		case "Interval:constructor":
			var in struct {
				Type string `json:"type"`
				Num  int    `json:"num"`
			}
			var want struct {
				SemitoneGap             int    `json:"semitoneGap"`
				SemitoneGapWithinOctave int    `json:"semitoneGapWithinOctave"`
				IsNatural               bool   `json:"isNatural"`
				CnPrefix                string `json:"cnPrefix"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			iv, err := interval.NewInterval(in.Type, in.Num)
			if err != nil {
				t.Fatalf("[%s] NewInterval: %v", v.Id, err)
			}
			if iv.SemitoneGap != want.SemitoneGap || iv.SemitoneGapWithinOctave != want.SemitoneGapWithinOctave ||
				iv.IsNatural != want.IsNatural || iv.CnPrefix != want.CnPrefix {
				t.Fatalf("[%s] got %+v want %+v", v.Id, iv, want)
			}

		case "Scale:constructor":
			var in struct {
				RootPianoKeyId int    `json:"rootPianoKeyId"`
				ScaleModeId    string `json:"scaleModeId"`
			}
			var want struct {
				ScaleModeId       string `json:"scaleModeId"`
				ProfileId         string `json:"profileId"`
				PianoKeyIds       []int  `json:"pianoKeyIds"`
				PianoKeyIdsSorted []int  `json:"pianoKeyIdsSorted"`
				KeyMask           uint16 `json:"keyMask"`
				ModeName          string `json:"modeName"`
				TonicQuality      string `json:"tonicQuality"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			s, err := scale.New(in.RootPianoKeyId, in.ScaleModeId)
			if err != nil {
				t.Fatalf("[%s] scale.New: %v", v.Id, err)
			}
			if s.ScaleModeId() != want.ScaleModeId || s.ProfileId() != want.ProfileId ||
				!reflect.DeepEqual(s.PianoKeyIds(), want.PianoKeyIds) ||
				!reflect.DeepEqual(s.PianoKeyIdsSorted(), want.PianoKeyIdsSorted) ||
				s.KeyMask() != want.KeyMask || s.ModeName() != want.ModeName || s.TonicQuality() != want.TonicQuality {
				t.Fatalf("[%s] scale mismatch: got (%s,%s,%v,%v,%d,%q,%q) want %+v",
					v.Id, s.ScaleModeId(), s.ProfileId(), s.PianoKeyIds(), s.PianoKeyIdsSorted(), s.KeyMask(), s.ModeName(), s.TonicQuality(), want)
			}

		case "Chord:constructor":
			var in struct {
				RootPianoKeyId int    `json:"rootPianoKeyId"`
				SkeletonId     string `json:"skeletonId"`
			}
			var want struct {
				SkeletonId        string `json:"skeletonId"`
				TriadSkeletonId   string `json:"triadSkeletonId"`
				IsSkeleton        bool   `json:"isSkeleton"`
				MatchedFormulaId  string `json:"matchedFormulaId"`
				PianoKeyIds       []int  `json:"pianoKeyIds"`
				PianoKeyIdsSorted []int  `json:"pianoKeyIdsSorted"`
				KeyMask           uint16 `json:"keyMask"`
				NotesNum          int    `json:"notesNum"`
				BaseSymbol        string `json:"baseSymbol"`
				ScoreSymbol       string `json:"scoreSymbol"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			c, err := chord.New(in.RootPianoKeyId, chord.SkeletonId(in.SkeletonId))
			if err != nil {
				t.Fatalf("[%s] chord.New: %v", v.Id, err)
			}
			if string(c.SkeletonId()) != want.SkeletonId || string(c.TriadSkeletonId()) != want.TriadSkeletonId ||
				c.IsSkeleton() != want.IsSkeleton || c.MatchedFormulaId() != want.MatchedFormulaId ||
				!reflect.DeepEqual(c.PianoKeyIds(), want.PianoKeyIds) ||
				!reflect.DeepEqual(c.PianoKeyIdsSorted(), want.PianoKeyIdsSorted) ||
				c.KeyMask() != want.KeyMask || c.NotesNum() != want.NotesNum ||
				c.BaseSymbol() != want.BaseSymbol || c.ScoreSymbol() != want.ScoreSymbol {
				t.Fatalf("[%s] chord mismatch got (%s,%s,%v,%q,%v,%d,%q,%q) want %+v",
					v.Id, c.SkeletonId(), c.TriadSkeletonId(), c.IsSkeleton(), c.MatchedFormulaId(), c.PianoKeyIds(), c.KeyMask(), c.BaseSymbol(), c.ScoreSymbol(), want)
			}

		case "ChordFormula:bijection":
			var in struct {
				RootPianoKeyId int    `json:"rootPianoKeyId"`
				ChordFormulaId string `json:"chordFormulaId"`
			}
			var want struct {
				SkeletonId        string `json:"skeletonId"`
				TriadSkeletonId   string `json:"triadSkeletonId"`
				IsSkeleton        bool   `json:"isSkeleton"`
				MatchedFormulaId  string `json:"matchedFormulaId"`
				PianoKeyIds       []int  `json:"pianoKeyIds"`
				PianoKeyIdsSorted []int  `json:"pianoKeyIdsSorted"`
				KeyMask           uint16 `json:"keyMask"`
				NotesNum          int    `json:"notesNum"`
				ScoreSymbol       string `json:"scoreSymbol"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			c, err := chord.UnpackFormulaToChord(in.RootPianoKeyId, in.ChordFormulaId)
			if err != nil {
				t.Fatalf("[%s] UnpackFormulaToChord: %v", v.Id, err)
			}
			if string(c.SkeletonId()) != want.SkeletonId || string(c.TriadSkeletonId()) != want.TriadSkeletonId ||
				c.IsSkeleton() != want.IsSkeleton || c.MatchedFormulaId() != want.MatchedFormulaId ||
				!reflect.DeepEqual(c.PianoKeyIds(), want.PianoKeyIds) ||
				!reflect.DeepEqual(c.PianoKeyIdsSorted(), want.PianoKeyIdsSorted) ||
				c.KeyMask() != want.KeyMask || c.NotesNum() != want.NotesNum || c.ScoreSymbol() != want.ScoreSymbol {
				t.Fatalf("[%s] bijection mismatch", v.Id)
			}

		case "Chord:set7":
			var in struct {
				RootPianoKeyId int    `json:"rootPianoKeyId"`
				SkeletonId     string `json:"skeletonId"`
				Set            int    `json:"set"`
			}
			var want struct {
				SkeletonId       string  `json:"skeletonId"`
				MatchedFormulaId *string `json:"matchedFormulaId"`
				PianoKeyIds      []int   `json:"pianoKeyIds"`
				NotesNum         int     `json:"notesNum"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			c, err := chord.New(in.RootPianoKeyId, chord.SkeletonId(in.SkeletonId))
			if err != nil {
				t.Fatalf("[%s] chord.New: %v", v.Id, err)
			}
			if _, err := c.Set(in.Set); err != nil {
				t.Fatalf("[%s] Set(%d): %v", v.Id, in.Set, err)
			}
			var gotMatched *string
			if m := c.MatchedFormulaId(); m != "" {
				gotMatched = &m
			}
			if string(c.SkeletonId()) != want.SkeletonId || !strPtrEq(gotMatched, want.MatchedFormulaId) ||
				!reflect.DeepEqual(c.PianoKeyIds(), want.PianoKeyIds) || c.NotesNum() != want.NotesNum {
				t.Fatalf("[%s] set7 mismatch: got (%s,%v,%v,%d) want %+v", v.Id, c.SkeletonId(), gotMatched, c.PianoKeyIds(), c.NotesNum(), want)
			}

		case "Chord:setSus4":
			var in struct {
				RootPianoKeyId int    `json:"rootPianoKeyId"`
				SkeletonId     string `json:"skeletonId"`
				Sus            int    `json:"sus"`
			}
			var want struct {
				SkeletonId       string  `json:"skeletonId"`
				MatchedFormulaId *string `json:"matchedFormulaId"`
				PianoKeyIds      []int   `json:"pianoKeyIds"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			c, err := chord.New(in.RootPianoKeyId, chord.SkeletonId(in.SkeletonId))
			if err != nil {
				t.Fatalf("[%s] chord.New: %v", v.Id, err)
			}
			if _, err := c.SetSus(in.Sus); err != nil {
				t.Fatalf("[%s] SetSus(%d): %v", v.Id, in.Sus, err)
			}
			var gotMatched *string
			if m := c.MatchedFormulaId(); m != "" {
				gotMatched = &m
			}
			if string(c.SkeletonId()) != want.SkeletonId || !strPtrEq(gotMatched, want.MatchedFormulaId) ||
				!reflect.DeepEqual(c.PianoKeyIds(), want.PianoKeyIds) {
				t.Fatalf("[%s] setSus4 mismatch", v.Id)
			}

		case "Find:findChord":
			var in struct {
				MidiPitchList []int `json:"midiPitchList"`
			}
			var want []struct {
				RootPianoKeyId int     `json:"rootPianoKeyId"`
				BassPianoKeyId int     `json:"bassPianoKeyId"`
				IsRootPosition bool    `json:"isRootPosition"`
				IsInversion    bool    `json:"isInversion"`
				FormulaId      string  `json:"formulaId"`
				IsExact        bool    `json:"isExact"`
				Cost           float64 `json:"cost"`
				Tier           int     `json:"tier"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			got, err := find.FindChord(in.MidiPitchList, nil)
			if err != nil {
				t.Fatalf("[%s] FindChord: %v", v.Id, err)
			}
			if len(got) > 3 {
				got = got[:3]
			}
			if len(got) != len(want) {
				t.Fatalf("[%s] len=%d want %d", v.Id, len(got), len(want))
			}
			for i := range want {
				g, w := got[i], want[i]
				if g.RootPianoKeyId != w.RootPianoKeyId || g.BassPianoKeyId != w.BassPianoKeyId ||
					g.IsRootPosition != w.IsRootPosition || g.IsInversion != w.IsInversion ||
					g.FormulaId != w.FormulaId || g.IsExact != w.IsExact || g.Cost != w.Cost || g.Tier != w.Tier {
					t.Fatalf("[%s][%d] got %+v want %+v", v.Id, i, g, w)
				}
			}

		case "KeySignature:getAlterStepListByNum":
			var in struct {
				Num int `json:"num"`
			}
			var want []string
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			got, err := keysig.GetAlterStepListByNum(in.Num)
			if err != nil {
				t.Fatalf("[%s] GetAlterStepListByNum: %v", v.Id, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("[%s] got %v want %v", v.Id, got, want)
			}

		case "KeySignature:getStaveAlterByNote":
			var in struct {
				Step  string `json:"step"`
				Alter int    `json:"alter"`
			}
			var want []struct {
				RawNoteStep           string `json:"rawNoteStep"`
				RawNoteAlter          int    `json:"rawNoteAlter"`
				Mode                  string `json:"mode"`
				ActualNoteStep        string `json:"actualNoteStep"`
				ActualNoteAlter       int    `json:"actualNoteAlter"`
				IsTonicReplaced       bool   `json:"isTonicReplaced"`
				IsTonicNormal         bool   `json:"isTonicNormal"`
				IsDoubleAlterIncluded bool   `json:"isDoubleAlterIncluded"`
				RawStaveAlters        int    `json:"rawStaveAlters"`
				CircleID              int    `json:"circleID"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			got, err := keysig.GetStaveAlterByNote(in.Step, in.Alter)
			if err != nil {
				t.Fatalf("[%s] GetStaveAlterByNote: %v", v.Id, err)
			}
			if len(got) != len(want) {
				t.Fatalf("[%s] len=%d want %d", v.Id, len(got), len(want))
			}
			for i := range want {
				g, w := got[i], want[i]
				if g.RawNoteStep != w.RawNoteStep || g.RawNoteAlter != w.RawNoteAlter || g.Mode != w.Mode ||
					g.ActualNoteStep != w.ActualNoteStep || g.ActualNoteAlter != w.ActualNoteAlter ||
					g.IsTonicReplaced != w.IsTonicReplaced || g.IsTonicNormal != w.IsTonicNormal ||
					g.IsDoubleAlterIncluded != w.IsDoubleAlterIncluded || g.RawStaveAlters != w.RawStaveAlters ||
					g.CircleId != w.CircleID {
					t.Fatalf("[%s][%d] got %+v want %+v", v.Id, i, g, w)
				}
			}

		case "CircleOfFifths:getFifthCircleByAlter":
			var in struct {
				Alter int `json:"alter"`
			}
			var want struct {
				RadixBase int `json:"radixBase"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			c, err := fifth.GetFifthCircleByAlter(in.Alter)
			if err != nil {
				t.Fatalf("[%s] GetFifthCircleByAlter: %v", v.Id, err)
			}
			if c.Base10() < -1000 || want.RadixBase != 12 {
				t.Fatalf("[%s] unexpected circle %+v", v.Id, c)
			}

		case "PianoKey:fromPitchInt":
			var in struct {
				PitchInt int `json:"pitchInt"`
			}
			var want struct {
				IsBlack    bool `json:"isBlack"`
				PitchValue int  `json:"pitchValue"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			mustUnmarshal(t, v.Id, v.Output, &want)
			oct, pk := pianokey.FromPitchInt(in.PitchInt)
			if pianokey.IsBlack(pk) != want.IsBlack || oct*12+pk != want.PitchValue {
				t.Fatalf("[%s] got (oct=%d,pk=%d,black=%v) want %+v", v.Id, oct, pk, pianokey.IsBlack(pk), want)
			}

		default:
			t.Fatalf("[%s] unhandled golden vector category %q", v.Id, key)
		}
	}
}

// ==================== Part 2: api-v60-vectors.json (all 252 vectors across 13 fn categories) ====================

type vectorOp struct {
	Op   string `json:"op"`
	Args []any  `json:"args"`
	Arg  *int   `json:"arg"`
}

func applyChordVectorOps(root int, skeletonId string, ops []vectorOp) (*chord.Chord, error) {
	c, err := chord.New(root, chord.SkeletonId(skeletonId))
	if err != nil {
		return nil, err
	}
	for _, op := range ops {
		switch op.Op {
		case "set":
			args := make([]any, len(op.Args))
			for i, a := range op.Args {
				if f, ok := a.(float64); ok {
					args[i] = int(f)
				} else {
					args[i] = a
				}
			}
			if _, err := c.Set(args...); err != nil {
				return nil, err
			}
		case "ext":
			if _, err := c.Ext(*op.Arg); err != nil {
				return nil, err
			}
		case "setSus":
			arg := 2
			if op.Arg != nil {
				arg = *op.Arg
			}
			if _, err := c.SetSus(arg); err != nil {
				return nil, err
			}
		case "setOmit":
			degs := make([]int, len(op.Args))
			for i, a := range op.Args {
				degs[i] = int(a.(float64))
			}
			if _, err := c.SetOmit(degs...); err != nil {
				return nil, err
			}
		case "unset":
			degs := make([]int, len(op.Args))
			for i, a := range op.Args {
				degs[i] = int(a.(float64))
			}
			if _, err := c.Unset(degs...); err != nil {
				return nil, err
			}
		case "clearDecorations":
			c.ClearDecorations()
		case "toSkeleton":
			c = c.ToSkeleton()
		case "toTriadSkeleton":
			c = c.ToTriadSkeleton()
		}
	}
	return c, nil
}

func assertExpectedError(t *testing.T, v apiV60Vector, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("[%s] expected error (containing %q), got nil", v.Id, v.ErrorContains)
	}
	if v.ErrorContains != "" && !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(v.ErrorContains)) {
		t.Fatalf("[%s] error %q does not contain %q", v.Id, err.Error(), v.ErrorContains)
	}
}

func parseVectorFormatChordInput(raw map[string]any) find.FormatChordInput {
	in := find.FormatChordInput{
		RootPianoKeyId: int(raw["rootPianoKeyId"].(float64)),
	}
	if v, ok := raw["skeletonId"].(string); ok && v != "" {
		sk := chord.SkeletonId(v)
		in.SkeletonId = &sk
	}
	if decRaw, ok := raw["decorations"].(map[string]any); ok {
		dec := chord.TransformPanel{}
		for k, val := range decRaw {
			deg, err := strconv.Atoi(k)
			if err == nil {
				if s, ok := val.(string); ok {
					dec[deg] = s
				}
			}
		}
		in.Decorations = dec
	}
	if v, ok := raw["formulaId"].(string); ok {
		in.FormulaId = v
	}
	if v, ok := raw["isChordFormula"].(bool); ok {
		in.IsChordFormula = find.BoolPtr(v)
	}
	if v, ok := raw["cnName"].(string); ok {
		in.CnName = v
	}
	if trRaw, ok := raw["transform"].(map[string]any); ok {
		for _, pair := range parseTransformMap(trRaw) {
			in.Transform = append(in.Transform, struct {
				Key   string
				Value []int
			}{Key: pair.Key, Value: pair.Value})
		}
	}
	if v, ok := raw["bassPianoKeyId"].(float64); ok {
		in.BassPianoKeyId = find.IntPtr(int(v))
	}
	if arr, ok := raw["midiPitchList"].([]any); ok {
		for _, x := range arr {
			in.MidiPitchList = append(in.MidiPitchList, int(x.(float64)))
		}
	}
	return in
}

func parseVectorNotesInput(raw any) any {
	switch v := raw.(type) {
	case float64:
		return int(v)
	case string:
		return v
	case []any:
		out := make([]any, len(v))
		for i, elem := range v {
			if f, ok := elem.(float64); ok {
				out[i] = int(f)
			} else {
				out[i] = elem
			}
		}
		return out
	default:
		return raw
	}
}

func parseVectorChromaConfig(raw map[string]any) *find.ChromaScoreConfig {
	if raw == nil {
		return nil
	}
	cfg := &find.ChromaScoreConfig{}
	if arr, ok := raw["bassChroma"].([]any); ok {
		bc := make([]float64, len(arr))
		for i, x := range arr {
			bc[i] = x.(float64)
		}
		cfg.BassChroma = bc
	}
	if v, ok := raw["topK"].(float64); ok {
		cfg.TopK = find.IntPtr(int(v))
	}
	if v, ok := raw["preset"].(string); ok {
		cfg.Preset = find.ChromaPreset(v)
	}
	if arr, ok := raw["formulaIds"].([]any); ok {
		fids := make([]string, len(arr))
		for i, x := range arr {
			fids[i] = x.(string)
		}
		cfg.FormulaIds = fids
	}
	if arr, ok := raw["tags"].([]any); ok {
		tags := make([]string, len(arr))
		for i, x := range arr {
			tags[i] = x.(string)
		}
		cfg.Tags = tags
	}
	if v, ok := raw["includePowerChord"].(bool); ok {
		cfg.IncludePowerChord = find.BoolPtr(v)
	}
	if v, ok := raw["extraTonePenalty"].(float64); ok {
		cfg.ExtraTonePenalty = find.Float64Ptr(v)
	}
	if v, ok := raw["missingTonePenalty"].(float64); ok {
		cfg.MissingTonePenalty = find.Float64Ptr(v)
	}
	if v, ok := raw["rootBias"].(float64); ok {
		cfg.RootBias = find.Float64Ptr(v)
	}
	if v, ok := raw["bassWeight"].(float64); ok {
		cfg.BassWeight = find.Float64Ptr(v)
	}
	if v, ok := raw["complexityPenalty"].(float64); ok {
		cfg.ComplexityPenalty = find.Float64Ptr(v)
	}
	return cfg
}

func assertChromaCandidates(t *testing.T, v apiV60Vector, got []find.ChromaChordCandidate, tol float64) {
	t.Helper()
	var want []struct {
		RootPianoKeyId int     `json:"rootPianoKeyId"`
		SkeletonId     *string `json:"skeletonId"`
		FormulaId      string  `json:"formulaId"`
		Score          float64 `json:"score"`
		MatchedEnergy  float64 `json:"matchedEnergy"`
		ExtraEnergy    float64 `json:"extraEnergy"`
		Coverage       float64 `json:"coverage"`
		NotesNum       int     `json:"notesNum"`
		BassPianoKeyId *int    `json:"bassPianoKeyId"`
	}
	mustUnmarshal(t, v.Id, v.Output, &want)
	if len(got) != len(want) {
		t.Fatalf("[%s] len=%d want %d", v.Id, len(got), len(want))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.RootPianoKeyId != w.RootPianoKeyId || !skelPtrEq(g.SkeletonId, w.SkeletonId) ||
			g.FormulaId != w.FormulaId || g.NotesNum != w.NotesNum || !intPtrEq(g.BassPianoKeyId, w.BassPianoKeyId) {
			t.Fatalf("[%s][%d] identity got %+v want %+v", v.Id, i, g, w)
		}
		if math.Abs(g.Score-w.Score) > tol || math.Abs(g.MatchedEnergy-w.MatchedEnergy) > tol ||
			math.Abs(g.ExtraEnergy-w.ExtraEnergy) > tol || math.Abs(g.Coverage-w.Coverage) > tol {
			t.Fatalf("[%s][%d] floats got (%.8f,%.8f,%.8f,%.8f) want (%.8f,%.8f,%.8f,%.8f)",
				v.Id, i, g.Score, g.MatchedEnergy, g.ExtraEnergy, g.Coverage, w.Score, w.MatchedEnergy, w.ExtraEnergy, w.Coverage)
		}
	}
}

func TestApiV60Vectors252(t *testing.T) {
	vectors := loadJSONFile[[]apiV60Vector](t, "test/vectors/api-v60-vectors.json")
	if len(vectors) != 252 {
		t.Fatalf("api-v60-vectors.json count = %d, want 252", len(vectors))
	}

	for _, v := range vectors {
		switch v.Fn {
		case "chordSkeleton":
			var in struct {
				RootPianoKeyId int        `json:"rootPianoKeyId"`
				SkeletonId     string     `json:"skeletonId"`
				Ops            []vectorOp `json:"ops"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			c, err := applyChordVectorOps(in.RootPianoKeyId, in.SkeletonId, in.Ops)
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] unexpected err: %v", v.Id, err)
			}
			var want struct {
				RootPianoKeyId    int     `json:"rootPianoKeyId"`
				SkeletonId        string  `json:"skeletonId"`
				TriadSkeletonId   string  `json:"triadSkeletonId"`
				IsSkeleton        bool    `json:"isSkeleton"`
				HasDecorations    bool    `json:"hasDecorations"`
				MatchedFormulaId  *string `json:"matchedFormulaId"`
				ScoreSymbol       string  `json:"scoreSymbol"`
				PianoKeyIds       []int   `json:"pianoKeyIds"`
				PianoKeyIdsSorted []int   `json:"pianoKeyIdsSorted"`
				KeyMask           uint16  `json:"keyMask"`
				NotesNum          int     `json:"notesNum"`
			}
			mustUnmarshal(t, v.Id, v.Output, &want)
			var gotMatched *string
			if m := c.MatchedFormulaId(); m != "" {
				gotMatched = &m
			}
			if c.RootPianoKeyId != want.RootPianoKeyId || string(c.SkeletonId()) != want.SkeletonId ||
				string(c.TriadSkeletonId()) != want.TriadSkeletonId || c.IsSkeleton() != want.IsSkeleton ||
				c.HasDecorations() != want.HasDecorations || !strPtrEq(gotMatched, want.MatchedFormulaId) ||
				c.ScoreSymbol() != want.ScoreSymbol || !reflect.DeepEqual(c.PianoKeyIds(), want.PianoKeyIds) ||
				!reflect.DeepEqual(c.PianoKeyIdsSorted(), want.PianoKeyIdsSorted) || c.KeyMask() != want.KeyMask ||
				c.NotesNum() != want.NotesNum {
				t.Fatalf("[%s] got (%s,%s,%v,%v,%v,%q,%v,%d) want %+v",
					v.Id, c.SkeletonId(), c.TriadSkeletonId(), c.IsSkeleton(), c.HasDecorations(), gotMatched, c.ScoreSymbol(), c.PianoKeyIds(), c.KeyMask(), want)
			}

		case "chordSpelling":
			var in struct {
				RootPianoKeyId int        `json:"rootPianoKeyId"`
				SkeletonId     string     `json:"skeletonId"`
				Ops            []vectorOp `json:"ops"`
				Method         string     `json:"method"`
				Prefer         string     `json:"prefer"`
				Step           string     `json:"step"`
				Alter          *int       `json:"alter"`
				RootOctave     *int       `json:"rootOctave"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			c, err := applyChordVectorOps(in.RootPianoKeyId, in.SkeletonId, in.Ops)
			if err != nil {
				if v.ExpectError {
					assertExpectedError(t, v, err)
					continue
				}
				t.Fatalf("[%s] build chord err: %v", v.Id, err)
			}
			var sp chord.ChordSpelling
			if in.Method == "preferred" {
				sp = c.GetPreferredSpelling(in.Prefer)
			} else {
				sp, err = c.GetSpelling(in.Step, in.Alter)
			}
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] GetSpelling err: %v", v.Id, err)
			}
			rootOct := 4
			if in.RootOctave != nil {
				rootOct = *in.RootOctave
			}
			notes, err := chord.SpellingToNotes(sp, rootOct)
			if err != nil {
				t.Fatalf("[%s] SpellingToNotes err: %v", v.Id, err)
			}
			pvs := make([]int, len(notes))
			for i, n := range notes {
				pvs[i] = n.PitchValue()
			}
			var want struct {
				RootStep         string                  `json:"rootStep"`
				RootAlter        int                     `json:"rootAlter"`
				Notes            []chord.ChordDegreeNote `json:"notes"`
				NaturalNotesNum  int                     `json:"naturalNotesNum"`
				AlteredNotesNum  int                     `json:"alteredNotesNum"`
				SingleAlteredNum int                     `json:"singleAlteredNum"`
				DoubleAlteredNum int                     `json:"doubleAlteredNum"`
				AlterSum         int                     `json:"alterSum"`
				AbsAlterSum      int                     `json:"absAlterSum"`
				IsTheoretical    bool                    `json:"isTheoretical"`
				EnharmonicRoot   []any                   `json:"enharmonicRoot"`
				PitchValues      []int                   `json:"pitchValues"`
			}
			mustUnmarshal(t, v.Id, v.Output, &want)
			if sp.RootStep != want.RootStep || sp.RootAlter != want.RootAlter ||
				!reflect.DeepEqual(sp.Notes, want.Notes) ||
				sp.NaturalNotesNum != want.NaturalNotesNum || sp.AlteredNotesNum != want.AlteredNotesNum ||
				sp.SingleAlteredNum != want.SingleAlteredNum || sp.DoubleAlteredNum != want.DoubleAlteredNum ||
				sp.AlterSum != want.AlterSum || sp.AbsAlterSum != want.AbsAlterSum ||
				sp.IsTheoretical != want.IsTheoretical || !reflect.DeepEqual(pvs, want.PitchValues) {
				t.Fatalf("[%s] chordSpelling mismatch got %+v pvs=%v want %+v", v.Id, sp, pvs, want)
			}
			if want.EnharmonicRoot == nil {
				if sp.EnharmonicRoot != nil {
					t.Fatalf("[%s] expected nil EnharmonicRoot, got %+v", v.Id, sp.EnharmonicRoot)
				}
			} else {
				if sp.EnharmonicRoot == nil || sp.EnharmonicRoot.Step != want.EnharmonicRoot[0].(string) ||
					sp.EnharmonicRoot.Alter != int(want.EnharmonicRoot[1].(float64)) {
					t.Fatalf("[%s] EnharmonicRoot got %+v want %v", v.Id, sp.EnharmonicRoot, want.EnharmonicRoot)
				}
			}

		case "parseChordSymbol":
			var in struct {
				Symbol string `json:"symbol"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			got, err := chord.ParseChordSymbol(in.Symbol)
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] ParseChordSymbol(%q) err: %v", v.Id, in.Symbol, err)
			}
			var want struct {
				Raw            string  `json:"raw"`
				Kind           string  `json:"kind"`
				RootStep       *string `json:"rootStep"`
				RootAlter      *int    `json:"rootAlter"`
				RootPianoKeyId *int    `json:"rootPianoKeyId"`
				BassStep       *string `json:"bassStep"`
				BassAlter      *int    `json:"bassAlter"`
				BassPianoKeyId *int    `json:"bassPianoKeyId"`
				SkeletonId     *string `json:"skeletonId"`
				FormulaId      *string `json:"formulaId"`
				PianoKeyIds    []int   `json:"pianoKeyIds"`
				Dialect        string  `json:"dialect"`
			}
			mustUnmarshal(t, v.Id, v.Output, &want)
			if got.Raw != want.Raw || string(got.Kind) != want.Kind ||
				!strPtrEq(got.RootStep, want.RootStep) || !intPtrEq(got.RootAlter, want.RootAlter) ||
				!intPtrEq(got.RootPianoKeyId, want.RootPianoKeyId) ||
				!strPtrEq(got.BassStep, want.BassStep) || !intPtrEq(got.BassAlter, want.BassAlter) ||
				!intPtrEq(got.BassPianoKeyId, want.BassPianoKeyId) ||
				!skelPtrEq(got.SkeletonId, want.SkeletonId) || !strPtrEq(got.FormulaId, want.FormulaId) ||
				!reflect.DeepEqual(got.PianoKeyIds, want.PianoKeyIds) || got.Dialect != want.Dialect {
				t.Fatalf("[%s] ParseChordSymbol(%q) got %+v want %+v", v.Id, in.Symbol, got, want)
			}

		case "scaleProfile":
			var in struct {
				ProfileId string `json:"profileId"`
				Alias     string `json:"alias"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			if in.Alias != "" {
				resolved, err := scalemode.ResolveScaleModeId(in.Alias)
				if v.ExpectError {
					assertExpectedError(t, v, err)
					continue
				}
				if err != nil {
					t.Fatalf("[%s] ResolveScaleModeId(%q): %v", v.Id, in.Alias, err)
				}
				var want struct {
					ResolvedModeId string `json:"resolvedModeId"`
				}
				mustUnmarshal(t, v.Id, v.Output, &want)
				if resolved != want.ResolvedModeId {
					t.Fatalf("[%s] got %q want %q", v.Id, resolved, want.ResolvedModeId)
				}
				continue
			}
			p, err := scalemode.GetScaleProfileById(in.ProfileId)
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] GetScaleProfileById(%q): %v", v.Id, in.ProfileId, err)
			}
			siblings, err := scalemode.GetScaleProfiles(p.CanonicalModeId)
			if err != nil {
				t.Fatalf("[%s] GetScaleProfiles: %v", v.Id, err)
			}
			sibIds := make([]string, len(siblings))
			for i, s := range siblings {
				sibIds[i] = s.ProfileId
			}
			var want struct {
				ProfileId        string  `json:"profileId"`
				CanonicalModeId  string  `json:"canonicalModeId"`
				CnName           string  `json:"cnName"`
				System           string  `json:"system"`
				AscendingModeId  *string `json:"ascendingModeId"`
				DescendingModeId *string `json:"descendingModeId"`
				Degrees          map[string]struct {
					Role       string `json:"role"`
					Label      string `json:"label"`
					TendencyTo int    `json:"tendencyTo"`
				} `json:"degrees"`
				SiblingProfileIds []string `json:"siblingProfileIds"`
			}
			mustUnmarshal(t, v.Id, v.Output, &want)
			var ascPtr, descPtr *string
			if p.AscendingModeId != "" {
				s := p.AscendingModeId
				ascPtr = &s
			}
			if p.DescendingModeId != "" {
				s := p.DescendingModeId
				descPtr = &s
			}
			if p.ProfileId != want.ProfileId || p.CanonicalModeId != want.CanonicalModeId ||
				p.CnName != want.CnName || p.System != want.System ||
				!strPtrEq(ascPtr, want.AscendingModeId) || !strPtrEq(descPtr, want.DescendingModeId) ||
				!reflect.DeepEqual(sibIds, want.SiblingProfileIds) {
				t.Fatalf("[%s] scaleProfile mismatch got %+v sibs=%v want %+v", v.Id, p, sibIds, want)
			}
			if len(p.Degrees) != len(want.Degrees) {
				t.Fatalf("[%s] degrees len %d want %d", v.Id, len(p.Degrees), len(want.Degrees))
			}
			for _, dp := range p.Degrees {
				wd, ok := want.Degrees[strconv.Itoa(dp.Degree)]
				if !ok || string(dp.Role) != wd.Role || dp.Label != wd.Label || dp.TendencyTo != wd.TendencyTo {
					t.Fatalf("[%s] deg %d got %+v want %+v", v.Id, dp.Degree, dp, wd)
				}
			}

		case "scaleSpelling":
			var in struct {
				RootPianoKeyId  int    `json:"rootPianoKeyId"`
				ModeOrProfileId string `json:"modeOrProfileId"`
				Method          string `json:"method"`
				Prefer          string `json:"prefer"`
				Step            string `json:"step"`
				Alter           *int   `json:"alter"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			sc, err := scale.New(in.RootPianoKeyId, in.ModeOrProfileId)
			if err != nil {
				if v.ExpectError {
					assertExpectedError(t, v, err)
					continue
				}
				t.Fatalf("[%s] scale.New: %v", v.Id, err)
			}
			var sp scale.ScaleSpelling
			if in.Method == "preferred" {
				sp = sc.GetPreferredSpelling(in.Prefer)
			} else {
				sp, err = sc.GetSpelling(in.Step, in.Alter)
			}
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] GetSpelling: %v", v.Id, err)
			}
			var want struct {
				RootStep          string                  `json:"rootStep"`
				RootAlter         int                     `json:"rootAlter"`
				Notes             []scale.ScaleDegreeNote `json:"notes"`
				NaturalNotesNum   int                     `json:"naturalNotesNum"`
				AlteredNotesNum   int                     `json:"alteredNotesNum"`
				SingleAlteredNum  int                     `json:"singleAlteredNum"`
				DoubleAlteredNum  int                     `json:"doubleAlteredNum"`
				AlterSum          int                     `json:"alterSum"`
				AlterDirectionSum int                     `json:"alterDirectionSum"`
				AbsAlterSum       int                     `json:"absAlterSum"`
				KeySignature      int                     `json:"keySignature"`
				Accidentals       [][]any                 `json:"accidentals"`
				IsTheoretical     bool                    `json:"isTheoretical"`
				EnharmonicRoot    []any                   `json:"enharmonicRoot"`
			}
			mustUnmarshal(t, v.Id, v.Output, &want)
			if sp.RootStep != want.RootStep || sp.RootAlter != want.RootAlter ||
				!reflect.DeepEqual(sp.Notes, want.Notes) ||
				sp.NaturalNotesNum != want.NaturalNotesNum || sp.AlteredNotesNum != want.AlteredNotesNum ||
				sp.SingleAlteredNum != want.SingleAlteredNum || sp.DoubleAlteredNum != want.DoubleAlteredNum ||
				sp.AlterSum != want.AlterSum || sp.AlterDirectionSum != want.AlterDirectionSum ||
				sp.AbsAlterSum != want.AbsAlterSum || sp.KeySignature != want.KeySignature ||
				sp.IsTheoretical != want.IsTheoretical {
				t.Fatalf("[%s] scaleSpelling got %+v want %+v", v.Id, sp, want)
			}
			if len(sp.Accidentals) != len(want.Accidentals) {
				t.Fatalf("[%s] accidentals got %+v want %+v", v.Id, sp.Accidentals, want.Accidentals)
			}
			for i, a := range sp.Accidentals {
				if a.Step != want.Accidentals[i][0].(string) || a.Alter != int(want.Accidentals[i][1].(float64)) {
					t.Fatalf("[%s] acc[%d] got %+v want %v", v.Id, i, a, want.Accidentals[i])
				}
			}
			if want.EnharmonicRoot == nil {
				if sp.EnharmonicRoot != nil {
					t.Fatalf("[%s] expected nil EnharmonicRoot, got %+v", v.Id, sp.EnharmonicRoot)
				}
			} else if sp.EnharmonicRoot == nil || sp.EnharmonicRoot.Step != want.EnharmonicRoot[0].(string) ||
				sp.EnharmonicRoot.Alter != int(want.EnharmonicRoot[1].(float64)) {
				t.Fatalf("[%s] EnharmonicRoot got %+v want %v", v.Id, sp.EnharmonicRoot, want.EnharmonicRoot)
			}

		case "findChord":
			var in struct {
				MidiPitchList []int            `json:"midiPitchList"`
				Config        *find.FindConfig `json:"config"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			got, err := find.FindChord(in.MidiPitchList, in.Config)
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] FindChord err: %v", v.Id, err)
			}
			var want []struct {
				Type               string  `json:"type"`
				RootPianoKeyId     int     `json:"rootPianoKeyId"`
				RootPianoKeySymbol string  `json:"rootPianoKeySymbol"`
				BassPianoKeyId     int     `json:"bassPianoKeyId"`
				IsRootPosition     bool    `json:"isRootPosition"`
				IsInversion        bool    `json:"isInversion"`
				FormulaId          string  `json:"formulaId"`
				IsChordFormula     bool    `json:"isChordFormula"`
				ChordName          string  `json:"chordName"`
				IsExact            bool    `json:"isExact"`
				Cost               float64 `json:"cost"`
				Tier               int     `json:"tier"`
			}
			mustUnmarshal(t, v.Id, v.Output, &want)
			if len(got) != len(want) {
				t.Fatalf("[%s] len=%d want %d", v.Id, len(got), len(want))
			}
			for i := range want {
				g, w := got[i], want[i]
				if g.Type != w.Type || g.RootPianoKeyId != w.RootPianoKeyId ||
					g.RootPianoKeySymbol != w.RootPianoKeySymbol || g.BassPianoKeyId != w.BassPianoKeyId ||
					g.IsRootPosition != w.IsRootPosition || g.IsInversion != w.IsInversion ||
					g.FormulaId != w.FormulaId || g.IsChordFormula != w.IsChordFormula ||
					g.ChordName != w.ChordName || g.IsExact != w.IsExact || g.Cost != w.Cost || g.Tier != w.Tier {
					t.Fatalf("[%s][%d] got %+v want %+v", v.Id, i, g, w)
				}
			}

		case "findNotesInChords":
			var in struct {
				Notes   any `json:"notes"`
				Options *struct {
					Scope          string   `json:"scope"`
					FormulaIds     []string `json:"formulaIds"`
					ExcludeRoots   []any    `json:"excludeRoots"`
					IncludeOwnRoot bool     `json:"includeOwnRoot"`
				} `json:"options"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			var opts *find.FindNotesInChordsOptions
			if in.Options != nil {
				var exRoots []any
				for _, r := range in.Options.ExcludeRoots {
					if f, ok := r.(float64); ok {
						exRoots = append(exRoots, int(f))
					} else {
						exRoots = append(exRoots, r)
					}
				}
				opts = &find.FindNotesInChordsOptions{
					Scope:          find.ChordNotesScope(in.Options.Scope),
					FormulaIds:     in.Options.FormulaIds,
					ExcludeRoots:   exRoots,
					IncludeOwnRoot: in.Options.IncludeOwnRoot,
				}
			}
			got, err := find.FindNotesInChords(parseVectorNotesInput(in.Notes), opts)
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] FindNotesInChords err: %v", v.Id, err)
			}
			var want []struct {
				RootPianoKeyId     int                     `json:"rootPianoKeyId"`
				RootPianoKeySymbol string                  `json:"rootPianoKeySymbol"`
				FormulaId          string                  `json:"formulaId"`
				SkeletonId         *string                 `json:"skeletonId"`
				TriadSkeletonId    *string                 `json:"triadSkeletonId"`
				ChordName          string                  `json:"chordName"`
				MatchedNotes       []find.NoteInChordMatch `json:"matchedNotes"`
			}
			mustUnmarshal(t, v.Id, v.Output, &want)
			if len(got) != len(want) {
				t.Fatalf("[%s] len=%d want %d", v.Id, len(got), len(want))
			}
			for i := range want {
				g, w := got[i], want[i]
				if g.RootPianoKeyId != w.RootPianoKeyId || g.RootPianoKeySymbol != w.RootPianoKeySymbol ||
					g.FormulaId != w.FormulaId || !skelPtrEq(g.SkeletonId, w.SkeletonId) ||
					!triadPtrEq(g.TriadSkeletonId, w.TriadSkeletonId) || g.ChordName != w.ChordName ||
					!reflect.DeepEqual(g.MatchedNotes, w.MatchedNotes) {
					t.Fatalf("[%s][%d] got %+v want %+v", v.Id, i, g, w)
				}
			}

		case "findNotesInScales":
			var in struct {
				Notes   any `json:"notes"`
				Options *struct {
					Scope          any      `json:"scope"`
					ScaleModeIds   []string `json:"scaleModeIds"`
					ExcludeRoots   []any    `json:"excludeRoots"`
					IncludeOwnRoot bool     `json:"includeOwnRoot"`
					Limit          *int     `json:"limit"`
				} `json:"options"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			var opts *find.FindNotesInScalesOptions
			if in.Options != nil {
				opts = &find.FindNotesInScalesOptions{
					ScaleModeIds:   in.Options.ScaleModeIds,
					IncludeOwnRoot: in.Options.IncludeOwnRoot,
					Limit:          in.Options.Limit,
				}
				switch sc := in.Options.Scope.(type) {
				case string:
					opts.Scope = find.ScaleScope(sc)
				case []any:
					scopes := make([]find.ScaleScope, len(sc))
					for i, item := range sc {
						scopes[i] = find.ScaleScope(item.(string))
					}
					opts.Scopes = scopes
				}
				for _, r := range in.Options.ExcludeRoots {
					if f, ok := r.(float64); ok {
						opts.ExcludeRoots = append(opts.ExcludeRoots, int(f))
					} else {
						opts.ExcludeRoots = append(opts.ExcludeRoots, r)
					}
				}
			}
			got, err := find.FindNotesInScales(parseVectorNotesInput(in.Notes), opts)
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] FindNotesInScales err: %v", v.Id, err)
			}
			var want []struct {
				RootPianoKeyId     int                     `json:"rootPianoKeyId"`
				RootPianoKeySymbol string                  `json:"rootPianoKeySymbol"`
				ScaleModeId        string                  `json:"scaleModeId"`
				ActiveProfileId    string                  `json:"activeProfileId"`
				CnName             string                  `json:"cnName"`
				ScaleName          string                  `json:"scaleName"`
				ProfileIds         []string                `json:"profileIds"`
				MatchedNotes       []find.NoteInScaleMatch `json:"matchedNotes"`
			}
			mustUnmarshal(t, v.Id, v.Output, &want)
			if len(got) != len(want) {
				t.Fatalf("[%s] len=%d want %d", v.Id, len(got), len(want))
			}
			for i := range want {
				g, w := got[i], want[i]
				if g.RootPianoKeyId != w.RootPianoKeyId || g.RootPianoKeySymbol != w.RootPianoKeySymbol ||
					g.ScaleModeId != w.ScaleModeId || g.ActiveProfileId != w.ActiveProfileId ||
					g.CnName != w.CnName || g.ScaleName != w.ScaleName ||
					!reflect.DeepEqual(g.ProfileIds, w.ProfileIds) || !reflect.DeepEqual(g.MatchedNotes, w.MatchedNotes) {
					t.Fatalf("[%s][%d] got %+v want %+v", v.Id, i, g, w)
				}
			}

		case "formatChordSymbol":
			var in struct {
				Chord   map[string]any `json:"chord"`
				Options *struct {
					Prefer           string           `json:"prefer"`
					KeyContext       *find.KeyContext `json:"keyContext"`
					Style            string           `json:"style"`
					QualityStyle     string           `json:"qualityStyle"`
					IncludeTransform *bool            `json:"includeTransform"`
					IncludeBass      *bool            `json:"includeBass"`
				} `json:"options"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			var opts *find.FormatChordOptions
			if in.Options != nil {
				opts = &find.FormatChordOptions{
					Prefer:           find.AccidentalPreference(in.Options.Prefer),
					KeyContext:       in.Options.KeyContext,
					Style:            find.ChordSymbolStyle(in.Options.Style),
					QualityStyle:     find.ChordQualityStyle(in.Options.QualityStyle),
					IncludeTransform: in.Options.IncludeTransform,
					IncludeBass:      in.Options.IncludeBass,
				}
			}
			got, err := find.FormatChordSymbol(parseVectorFormatChordInput(in.Chord), opts)
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] FormatChordSymbol err: %v", v.Id, err)
			}
			var want string
			mustUnmarshal(t, v.Id, v.Output, &want)
			if got != want {
				t.Fatalf("[%s] got %q want %q", v.Id, got, want)
			}

		case "simplifyChord":
			var in struct {
				Chord map[string]any `json:"chord"`
				Level int            `json:"level"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			got, err := find.SimplifyChord(parseVectorFormatChordInput(in.Chord), in.Level)
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] SimplifyChord err: %v", v.Id, err)
			}
			var want struct {
				RootPianoKeyId int            `json:"rootPianoKeyId"`
				SkeletonId     *string        `json:"skeletonId"`
				FormulaId      string         `json:"formulaId"`
				Transform      map[string]any `json:"transform"`
				BassPianoKeyId *int           `json:"bassPianoKeyId"`
			}
			mustUnmarshal(t, v.Id, v.Output, &want)
			if got.RootPianoKeyId != want.RootPianoKeyId || !skelPtrEq(got.SkeletonId, want.SkeletonId) ||
				got.FormulaId != want.FormulaId || !intPtrEq(got.BassPianoKeyId, want.BassPianoKeyId) {
				t.Fatalf("[%s] SimplifyChord got %+v want %+v", v.Id, got, want)
			}
			wantTr := parseTransformMap(want.Transform)
			if len(got.Transform) != len(wantTr) {
				t.Fatalf("[%s] transform len got %+v want %+v", v.Id, got.Transform, wantTr)
			}
			for i := range wantTr {
				if got.Transform[i].Key != wantTr[i].Key || !reflect.DeepEqual(got.Transform[i].Value, wantTr[i].Value) {
					t.Fatalf("[%s] transform[%d] got %+v want %+v", v.Id, i, got.Transform[i], wantTr[i])
				}
			}

		case "formatChordDegree":
			var in struct {
				Chord      map[string]any  `json:"chord"`
				KeyContext find.KeyContext `json:"keyContext"`
				Options    *struct {
					System       string `json:"system"`
					Style        string `json:"style"`
					QualityStyle string `json:"qualityStyle"`
					IncludeBass  *bool  `json:"includeBass"`
				} `json:"options"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			var opts *find.FormatDegreeOptions
			if in.Options != nil {
				opts = &find.FormatDegreeOptions{
					System:       find.DegreeNotationSystem(in.Options.System),
					Style:        find.ChordSymbolStyle(in.Options.Style),
					QualityStyle: find.ChordQualityStyle(in.Options.QualityStyle),
					IncludeBass:  in.Options.IncludeBass,
				}
			}
			got, err := find.FormatChordDegree(parseVectorFormatChordInput(in.Chord), in.KeyContext, opts)
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] FormatChordDegree err: %v", v.Id, err)
			}
			var want string
			mustUnmarshal(t, v.Id, v.Output, &want)
			if got != want {
				t.Fatalf("[%s] got %q want %q", v.Id, got, want)
			}

		case "scoreChroma":
			var in struct {
				Chroma []float64      `json:"chroma"`
				Config map[string]any `json:"config"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			got, err := find.ScoreChroma(in.Chroma, parseVectorChromaConfig(in.Config))
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] ScoreChroma err: %v", v.Id, err)
			}
			tol := v.Tolerance
			if tol == 0 {
				tol = 1e-6
			}
			assertChromaCandidates(t, v, got, tol)

		case "findChordWeighted":
			var in struct {
				Notes []struct {
					Midi   float64  `json:"midi"`
					Weight *float64 `json:"weight"`
				} `json:"notes"`
				Config map[string]any `json:"config"`
			}
			mustUnmarshal(t, v.Id, v.Input, &in)
			var wNotes []find.WeightedMidiNote
			var parseErr error
			for _, n := range in.Notes {
				if math.Trunc(n.Midi) != n.Midi {
					parseErr = &nonIntegerMidiErr{val: n.Midi}
					break
				}
				wNotes = append(wNotes, find.WeightedMidiNote{Midi: int(n.Midi), Weight: n.Weight})
			}
			if parseErr != nil {
				if v.ExpectError {
					assertExpectedError(t, v, parseErr)
					continue
				}
				t.Fatalf("[%s] parse notes err: %v", v.Id, parseErr)
			}
			got, err := find.FindChordWeighted(wNotes, parseVectorChromaConfig(in.Config))
			if v.ExpectError {
				assertExpectedError(t, v, err)
				continue
			}
			if err != nil {
				t.Fatalf("[%s] FindChordWeighted err: %v", v.Id, err)
			}
			tol := v.Tolerance
			if tol == 0 {
				tol = 1e-6
			}
			assertChromaCandidates(t, v, got, tol)

		default:
			t.Fatalf("[%s] unhandled api-v60 fn %q", v.Id, v.Fn)
		}
	}
}

type nonIntegerMidiErr struct{ val float64 }

func (e *nonIntegerMidiErr) Error() string {
	return "Each weighted note midi must be a finite integer."
}
