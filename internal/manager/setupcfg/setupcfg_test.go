package setupcfg

import (
	"os"
	"testing"

	"github.com/open-component-model/deps/internal/dep"
	"github.com/open-component-model/deps/internal/manager"
	"github.com/open-component-model/deps/internal/patch"
	"github.com/open-component-model/deps/internal/pyreq"
)

type want struct {
	line                     int
	depType, name, ver, skip string
}

func extract(t *testing.T, file string) (string, []dep.Dep) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	deps, err := New().Extract("setup.cfg", b, manager.Env{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range deps {
		if d.Manager != Name || d.Datasource != "pypi" || d.Versioning != "pep440" {
			t.Errorf("%s: %+v", d.Name, d)
		}
		if d.Skip == "" && src[d.RefSpan.Start:d.RefSpan.End] != d.Range {
			t.Errorf("%s: span %q != range %q", d.Name, src[d.RefSpan.Start:d.RefSpan.End], d.Range)
		}
	}
	return src, deps
}

func check(t *testing.T, deps []dep.Dep, wants []want) {
	t.Helper()
	if len(deps) != len(wants) {
		t.Errorf("got %d deps, want %d", len(deps), len(wants))
	}
	for i := range min(len(deps), len(wants)) {
		d, w := deps[i], wants[i]
		if got := (want{d.Line, d.DepType, d.Name, d.Version, d.Skip}); got != w {
			t.Errorf("dep %d = %+v, want %+v", i, got, w)
		}
	}
}

// TestExtractOptionsAndExtras reads a setup.cfg with one-line, `;`-separated and continued
// values, markers, comments, `%(name)s` interpolations, repeated keys and a second
// `[options]` section indented with tabs.
func TestExtractOptionsAndExtras(t *testing.T) {
	_, deps := extract(t, "testdata/options-and-extras.cfg")
	u := pyreq.SkipUnconstrained
	check(t, deps, []want{
		{10, DepTypeInstall, "markdown-it-py", "2.2", ""},
		{11, DepTypeInstall, "mdurl", "0.1", ""},
		{11, DepTypeInstall, "Jinja2", "3.1.2", ""},
		{11, DepTypeInstall, "weasyprint", "52", ""},
		{13, DepTypeInstall, "lxml", "4.9.3", ""},
		{14, DepTypeInstall, "beautifulsoup4", "4.12", ""},
		{15, DepTypeInstall, "regex", ">=2023.6.3.", pyreq.SkipRange},
		{16, DepTypeInstall, "pyphen", "0.14", ""},
		{18, DepTypeInstall, "rich", "13.4", ""},
		{19, DepTypeInstall, "zc.lockfile", "3.0.post1", ""},
		{20, DepTypeInstall, "tomli", "2.0.1", ""},
		{22, DepTypeInstall, "platformdirs", "3.10", ""},
		{24, DepTypeSetup, "setuptools-scm", "7.1", ""},
		{25, DepTypeSetup, "wheel", "0.41", ""},
		{27, DepTypeTest, "exceptiongroup", "1.1", ""},
		{28, DepTypeTest, "hypothesis", "6.82", ""},
		{29, DepTypeTest, "pytest-xdist", "", u},
		{34, DepTypeExtra, "Pygments-Toml", "", u},
		{35, DepTypeExtra, "pygments-ansi-color", "", u},
		{39, DepTypeExtra, "watchdog", "3.0", ""},
		{40, DepTypeExtra, "uvicorn", "0.23.2", ""},
		{43, DepTypeExtra, "mkdocs", "1.5", ""},
		{44, DepTypeExtra, "mkdocs-material", "9.2", ""},
		{45, DepTypeExtra, "mike", "", u},
		{48, DepTypeExtra, "twine", "4.0.2", ""},
		{50, DepTypeExtra, "build", "1.0", ""},
		{51, DepTypeExtra, "check-manifest", "", u},
		{52, DepTypeExtra, "pyroma", "", u},
		{57, DepTypeInstall, "httpx", "0.24", ""},
		{58, DepTypeInstall, "anyio", "3.7", ""},
		{59, DepTypeInstall, "httpx", "0.24", ""},
		{60, DepTypeInstall, "cssselect2", "0.7", ""},
		{62, DepTypeInstall, "fonttools", "4.42.1", ""},
	})
	// The last python_requires wins, as setuptools reads the file.
	if deps[0].PythonConstraint != ">=3.8" {
		t.Errorf("python %q", deps[0].PythonConstraint)
	}
}

// TestExtractPytest uses pytest 7.0.0's setup.cfg.
func TestExtractPytest(t *testing.T) {
	src, deps := extract(t, "testdata/pytest-7.0.0.cfg")
	var names []string
	for _, d := range deps {
		names = append(names, d.DepType+":"+d.Name+"@"+d.Version)
		if d.PythonConstraint != ">=3.6" {
			t.Errorf("%s: python %q", d.Name, d.PythonConstraint)
		}
	}
	if len(deps) != 18 || deps[0].Name != "attrs" || deps[3].Range != ">=0.12,<2.0" || deps[9].Name != "setuptools" || deps[11].DepType != DepTypeExtra {
		t.Fatalf("%v", names)
	}
	edits, err := New().Edits(dep.Update{Dep: deps[3], NewVersion: "3.0.0", RangeStrategy: "replace"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := patch.Apply([]byte(src), edits)
	if err != nil {
		t.Fatal(err)
	}
	if after, _ := New().Extract("setup.cfg", out, manager.Env{}); after[3].Range != ">=3,<3.1" {
		t.Errorf("rewritten range %q", after[3].Range)
	}
}

func TestExtractInline(t *testing.T) {
	src := "[metadata]\nname = x\ninstall_requires = nope>=1\n[options]\ninstall_requires = file: requirements.txt\nsetup_requires: a>=1; python_version<'3.8'; b @ https://x/b.whl\n\t# c>=1\n; d>=1\nother =\n    e>=1\n"
	deps, err := New().Extract("setup.cfg", []byte(src), manager.Env{})
	if err != nil {
		t.Fatal(err)
	}
	check(t, deps, []want{
		{6, DepTypeSetup, "a", "1", ""},
		{6, DepTypeSetup, "b", "", pyreq.SkipURL},
	})
}

func TestManager(t *testing.T) {
	m := New()
	if !m.Match("pkg/setup.cfg") || m.Match("xsetup.cfg") || m.Name() != Name {
		t.Error("match")
	}
	d := dep.Dep{Range: ">=1.0", Version: "1.0", Versioning: "pep440"}
	if !m.(manager.RangeUpdater).InRange(d, "1.5") {
		t.Error("InRange")
	}
	if r, ok := m.(manager.RangeUpdater).NewRange(d, "2.0.0", "bump"); !ok || r != ">=2.0.0" {
		t.Errorf("NewRange = %q %v", r, ok)
	}
}
