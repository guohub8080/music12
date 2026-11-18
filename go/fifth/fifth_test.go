package fifth

import (
	"testing"

	"github.com/guohub8080/music12/go/v5/data"
)

func TestAlterToLocation(t *testing.T) {
	cases := []struct {
		alter, want int
	}{
		{0, 0}, {1, 1}, {-1, 11}, {-3, 9}, {7, 7}, {-7, 5},
	}
	for _, c := range cases {
		f, err := GetFifthCircleByAlter(c.alter)
		if err != nil {
			t.Fatalf("alter %d: %v", c.alter, err)
		}
		if f.Location() != c.want {
			t.Errorf("alter %d: location %d want %d", c.alter, f.Location(), c.want)
		}
	}
}

func TestTheoreticalKeySentinel(t *testing.T) {
	cases := []struct{ alter, enharmonic int }{
		{9, -3}, {8, -4}, {11, -1}, {12, 0}, {-10, 2}, {-8, 4},
	}
	for _, c := range cases {
		_, err := GetFifthCircleByAlter(c.alter)
		if err == nil {
			t.Fatalf("alter %d should throw", c.alter)
		}
		msg := err.Error()
		if !contains(msg, "enharmonic practical signature") {
			t.Errorf("alter %d: missing phrase in %q", c.alter, msg)
		}
		if !contains(msg, itoa(c.enharmonic)) {
			t.Errorf("alter %d: missing enharmonic %d in %q", c.alter, c.enharmonic, msg)
		}
	}
}

// TestFifthSentinelDocumented 哨兵防线存档测试（spec 固化的历史 bug 教训）：
// fifth.json 中 12 行理论调 CircleId=-1 是墓碑标记，不是合法圈位。
// 消费端把 -1 直接喂位置计算会被取模成 11（F 位）静默返回错误数据；
// 数据表从未错过，防线责任在消费端（本包 GetFifthCircleByAlter）。
func TestFifthSentinelDocumented(t *testing.T) {
	sentinels := 0
	replaced := 0
	for _, x := range data.Fifth {
		abs := x.RawStaveAlters
		if abs < 0 {
			abs = -abs
		}
		if abs >= 8 {
			sentinels++
			if x.CircleId != -1 {
				t.Errorf("|alter|=%d row should have CircleId=-1, got %d", abs, x.CircleId)
			}
			if !x.IsTonicReplaced {
				t.Errorf("|alter|=%d row should be isTonicReplaced", abs)
			}
		}
		if x.IsTonicReplaced {
			replaced++
		}
	}
	if sentinels != 12 {
		t.Errorf("expected 12 sentinel rows, got %d", sentinels)
	}
	if replaced < sentinels {
		t.Errorf("replaced %d < sentinels %d", replaced, sentinels)
	}
	if len(data.Fifth) != 42 {
		t.Errorf("table size %d", len(data.Fifth))
	}
}

func TestNoCircleFound(t *testing.T) {
	if _, err := GetFifthCircleByAlter(20); err == nil || !contains(err.Error(), "No circle found") {
		t.Errorf("alter 20: %v", err)
	}
	if _, err := GetFifthCircleByAlter(-20); err == nil || !contains(err.Error(), "No circle found") {
		t.Errorf("alter -20: %v", err)
	}
}

func TestMoveWrap(t *testing.T) {
	f := NewCircleOfFifths(11)
	if f.Move(1).Location() != 0 {
		t.Error("11+1 should wrap to 0")
	}
	if f.Move(2).Location() != 1 {
		t.Error("11+2 should land on 1")
	}
	if f.Move(1).CircleNumber() != 1 {
		t.Error("wrap should increment circleNumber")
	}
	if f.Move(0).Location() != 11 || f.Move(0).Base10() != 11 {
		t.Error("move(0) returns same position")
	}
}

func TestCirclesAndNormalStep(t *testing.T) {
	c := NewCircleOfFifths(0)
	if len(c.MajCircle()) == 0 {
		t.Error("majCircle empty at 0")
	}
	if c.MinCircle()[0].RawNoteStep != "A" {
		t.Errorf("minCircle[0] = %s", c.MinCircle()[0].RawNoteStep)
	}
	if len(c.Current()) < 2 {
		t.Errorf("current = %d", len(c.Current()))
	}
	s, err := GetNormalMajorStep(0)
	if err != nil || s != "C" {
		t.Errorf("normal(0) = %s %v", s, err)
	}
	s1, _ := GetNormalMajorStep(1)
	if s1 != "G" {
		t.Errorf("normal(1) = %s", s1)
	}
	s11, _ := GetNormalMajorStep(11)
	if s11 != "F" {
		t.Errorf("normal(11) = %s", s11)
	}
	if _, err := GetNormalMajorStep(99); err == nil {
		t.Error("99 should error")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	if neg {
		return "-" + digits
	}
	return digits
}
