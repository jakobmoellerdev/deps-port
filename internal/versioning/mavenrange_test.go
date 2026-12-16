package versioning

import "testing"

func TestParseMavenRange(t *testing.T) {
	for _, tc := range []struct {
		in    string
		ok    bool
		admit []string
		deny  []string
	}{
		{in: "[1.0,2.0)", ok: true, admit: []string{"1.0", "1.5", "1.9.9"}, deny: []string{"0.9", "2.0", "2.0.1"}},
		{in: "(,1.0]", ok: true, admit: []string{"0.1", "1.0"}, deny: []string{"1.0.1"}},
		{in: "[1.5,)", ok: true, admit: []string{"1.5", "99"}, deny: []string{"1.4"}},
		{in: "(1.0,2.0]", ok: true, admit: []string{"1.0.1", "2.0"}, deny: []string{"1.0", "2.1"}},
		{in: "[1.0]", ok: true, admit: []string{"1.0", "1"}, deny: []string{"1.1"}},
		{in: "(,1.0],[1.2,)", ok: true, admit: []string{"0.5", "1.2", "3"}, deny: []string{"1.1"}},
		{in: "[ 1.0 , 2.0 )", ok: true, admit: []string{"1.0"}, deny: []string{"2.0"}},
		{in: "[1.0"},
		{in: "(1.0)"},
		{in: "[,]"},
		{in: "[2.0,1.0)"},
		{in: "[1.0,1.0)"},
		{in: "[1.0,2.0) x"},
		{in: "1.0"},
		{in: "[1 0,2)"},
	} {
		r, err := ParseMavenRange(tc.in)
		if (err == nil) != tc.ok {
			t.Errorf("%q: err = %v", tc.in, err)
			continue
		}
		for _, v := range tc.admit {
			if !r.Admits(v) {
				t.Errorf("%q does not admit %s", tc.in, v)
			}
		}
		for _, v := range tc.deny {
			if r.Admits(v) {
				t.Errorf("%q admits %s", tc.in, v)
			}
		}
	}
	if r, _ := ParseMavenRange("[1,2)"); r.Admits("not a version!") {
		t.Error("admits an invalid version")
	}
}

// TestMavenRangeExtend: a range moves to admit a version above it at the precision of its
// bounds; a one-step range [N,N+1) (or [N,N+1-alpha), which also shuts out N+1's prereleases)
// moves both bounds; an inclusive upper bound becomes the version; an open one moves past it.
func TestMavenRangeExtend(t *testing.T) {
	for _, tc := range []struct{ in, v, want string }{
		{"[2.5]", "2.7", "[2.7]"},
		{"[3,4)", "6.1.8", "[6,7)"},
		{"[3,4-alpha)", "6.1.8", "[6,7-alpha)"},
		{"[3.0,4.0)", "4.3.2", "[3.0,4.4)"},
		{"[2.4.6,2.4.7)", "2.4.9", "[2.4.9,2.4.10)"},
		{"[2.0.0,2.4.17]", "2.4.18", "[2.0.0,2.4.18]"},
		{"[2.0.0,2.4.final]", "2.6.0", "[2.0.0,2.6.0]"},
		{"(,3.0]", "5.0.0", "(,5.0]"},
		{"(,3.0)", "3.0", "(,3.1)"},
		{"(,3.0],[3.2,3.5)", "3.7", "(,3.0],[3.2,3.8)"},
		{"[3.0,4.0)", "5.0-jre", "[3.0,5.1)"},
		{"[3.0,4.0)", "3.5", ""},    // admitted
		{"[3.0,)", "4.0", ""},       // admitted
		{"[4.0,)", "3.0", "[3.0,)"}, // below the floor: the floor moves
		{"[3.0,4.0)", "!", ""},
	} {
		r, err := ParseMavenRange(tc.in)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		got, ok := r.Extend(tc.in, tc.v)
		if ok != (tc.want != "") || got != tc.want {
			t.Errorf("Extend(%q, %s) = %q, %v, want %q", tc.in, tc.v, got, ok, tc.want)
		}
	}
}

// BenchmarkMavenInRange checks a registry-sized release list against the ranges of a
// dependency, as the maven, ant, clojure and sbt managers do for every candidate release
// (their InRange parses the range of the dep and asks it).
func BenchmarkMavenInRange(b *testing.B) {
	var cands []string
	for _, c := range benchCorpora() {
		if c.scheme == "maven" {
			cands = c.cands
		}
	}
	ranges := []string{"[1.0,2.0)", "(,1.0]", "[1.5,)", "[1.0]", "(,1.0],[1.2,)"}
	b.ReportAllocs()
	for b.Loop() {
		for _, rng := range ranges {
			for _, v := range cands {
				if r, err := ParseMavenRange(rng); err == nil {
					r.Admits(v)
				}
			}
		}
	}
}
