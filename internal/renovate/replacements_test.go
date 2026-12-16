package renovate

import (
	"slices"
	"strings"
	"testing"
)

// TestLoadReplacements: deps has no built-in replacements list, so every replacements:*
// preset in the chain becomes one warning pointing at rules with replacementName (also for
// replacements:all, which config:recommended pulls in: its users lose Renovate's moves), and no
// translation writes builtins.replacements or rules for them.
func TestLoadReplacements(t *testing.T) {
	const allNote = "warn replacements:all: deps ships no built-in replacements list, so Renovate's package moves (k8s.gcr.io to registry.k8s.io and the like) are not proposed; add rules with replacementName for the moves you need"
	named := func(preset string) string {
		return "warn replacements:" + preset + ": deps ships no built-in replacements list; add a rule with replacementName for this move"
	}
	tests := []struct {
		name, src   string
		presetRules bool // other presets of src add rules
		notes       []string
	}{
		{name: "no replacements preset", src: `{}`},
		{name: "replacements:all", src: `{extends: ['replacements:all']}`, notes: []string{allNote}},
		{name: "config:recommended extends replacements:all", src: `{extends: ['config:recommended']}`, presetRules: true, notes: []string{allNote}},
		{
			name:  "named presets beside replacements:all, one repeated",
			src:   `{extends: ['replacements:widget-core-to-scoped', 'replacements:all', 'replacements:quay-mirror-move', 'replacements:widget-core-to-scoped']}`,
			notes: []string{named("widget-core-to-scoped"), allNote, named("quay-mirror-move")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := load(t, tt.src)
			if err != nil {
				t.Fatal(err)
			}
			if y := string(res.YAML); strings.Contains(y, "\n  replacements:") || strings.Contains(y, " replacementName:") {
				t.Errorf("replacement settings in\n%s", y)
			}
			if got := section(t, res, "rules"); !tt.presetRules && got != strings.TrimPrefix(defaultExclusions, "\n") {
				t.Errorf("rules:\n%s\nwant only the default exclusions", got)
			}
			var got []string
			for _, n := range noteLines(res) {
				if strings.Contains(n, "replacements") {
					got = append(got, n)
				}
			}
			if !slices.Equal(got, tt.notes) {
				t.Errorf("notes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.notes, "\n"))
			}
		})
	}
}
