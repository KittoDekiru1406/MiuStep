package ui

import (
	"encoding/json"
	"regexp"
	"testing"
)

// Keep the optional translation complete as motion and settings labels evolve.
func TestVietnamese(t *testing.T) {
	var dictionary map[string]string
	if err := json.Unmarshal(Vietnamese, &dictionary); err != nil {
		t.Fatal(err)
	}
	lookup := regexp.MustCompile(`tr\("([^"]+)"\)`)
	for _, script := range [][]byte{App, Motion, Script, Samples} {
		for _, match := range lookup.FindAllSubmatch(script, -1) {
			if dictionary[string(match[1])] == "" {
				t.Errorf("missing translation for %q", match[1])
			}
		}
	}
}

func TestControlIDs(t *testing.T) {
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(`\bid="([^"]+)"`).FindAllSubmatch(Page, -1) {
		id := string(m[1])
		if ids[id] {
			t.Errorf("duplicate id %q", id)
		}
		ids[id] = true
	}
}
