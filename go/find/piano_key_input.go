package find

import (
	"fmt"
	"strings"

	"github.com/guohub8080/music12/go/v6/keymask"
	"github.com/guohub8080/music12/go/v6/pianokey"
)

var symbolToPianoKeyId = map[string]int{
	"C": 0, "P": 1, "D": 2, "Q": 3, "E": 4, "F": 5,
	"X": 6, "G": 7, "Y": 8, "A": 9, "Z": 10, "B": 11,
}

func normalizeSinglePianoKeyInput(input any, label string) (int, error) {
	switch v := input.(type) {
	case int:
		if v < 0 || v > 11 {
			return 0, fmt.Errorf("%s must be an integer between 0 and 11 (got %d).", label, v)
		}
		return v, nil
	case int8:
		return normalizeSinglePianoKeyInput(int(v), label)
	case int16:
		return normalizeSinglePianoKeyInput(int(v), label)
	case int32:
		return normalizeSinglePianoKeyInput(int(v), label)
	case int64:
		return normalizeSinglePianoKeyInput(int(v), label)
	case string:
		sym := strings.ToUpper(strings.TrimSpace(v))
		id, ok := symbolToPianoKeyId[sym]
		if !ok {
			return 0, fmt.Errorf("Invalid %s symbol %q: expected one of C/P/D/Q/E/F/X/G/Y/A/Z/B (accidental note names like C# or Bb are rejected).", label, v)
		}
		return id, nil
	default:
		return 0, fmt.Errorf("Invalid %s: expected pianoKeyId (0–11) or single-letter symbol.", label)
	}
}

func normalizePianoKeyInputs(notes any) ([]int, uint16, error) {
	var rawList []any
	switch v := notes.(type) {
	case nil:
		return nil, 0, fmt.Errorf("notes must contain at least 1 piano key.")
	case []int:
		rawList = make([]any, len(v))
		for i, item := range v {
			rawList[i] = item
		}
	case []string:
		rawList = make([]any, len(v))
		for i, item := range v {
			rawList[i] = item
		}
	case []any:
		rawList = v
	default:
		rawList = []any{v}
	}

	if len(rawList) == 0 {
		return nil, 0, fmt.Errorf("notes must contain at least 1 piano key.")
	}

	normalizedIds := make([]int, 0, len(rawList))
	seen := [12]bool{}
	for _, item := range rawList {
		id, err := normalizeSinglePianoKeyInput(item, "note")
		if err != nil {
			return nil, 0, err
		}
		if !seen[id] {
			seen[id] = true
			normalizedIds = append(normalizedIds, id)
		}
	}
	return normalizedIds, keymask.KeyMaskFromIds(normalizedIds), nil
}

func buildExcludedRootSet(normalizedIds []int, excludeRoots []any, includeOwnRoot bool) ([12]bool, error) {
	var excluded [12]bool
	if len(normalizedIds) == 1 && !includeOwnRoot {
		excluded[normalizedIds[0]] = true
	}
	for _, r := range excludeRoots {
		id, err := normalizeSinglePianoKeyInput(r, "excludeRoots item")
		if err != nil {
			return excluded, err
		}
		excluded[id] = true
	}
	return excluded, nil
}

func pianoKeySymbolOf(id int) string {
	return pianokey.Symbols[id]
}
