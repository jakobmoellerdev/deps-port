package engine

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/open-component-model/deps/internal/config"
	apkds "github.com/open-component-model/deps/internal/datasource/apk"
	"github.com/open-component-model/deps/internal/datasource/artifactory"
	"github.com/open-component-model/deps/internal/datasource/azuretasks"
	bazelds "github.com/open-component-model/deps/internal/datasource/bazel"
	bitriseds "github.com/open-component-model/deps/internal/datasource/bitrise"
	clojureds "github.com/open-component-model/deps/internal/datasource/clojure"
	condads "github.com/open-component-model/deps/internal/datasource/conda"
	"github.com/open-component-model/deps/internal/datasource/crate"
	"github.com/open-component-model/deps/internal/datasource/customds"
	"github.com/open-component-model/deps/internal/datasource/dart"
	"github.com/open-component-model/deps/internal/datasource/dartversion"
	debds "github.com/open-component-model/deps/internal/datasource/deb"
	denods "github.com/open-component-model/deps/internal/datasource/deno"
	dockerds "github.com/open-component-model/deps/internal/datasource/docker"
	"github.com/open-component-model/deps/internal/datasource/dotnetversion"
	"github.com/open-component-model/deps/internal/datasource/elmpackage"
	"github.com/open-component-model/deps/internal/datasource/endoflife"
	"github.com/open-component-model/deps/internal/datasource/flutterversion"
	"github.com/open-component-model/deps/internal/datasource/forge"
	"github.com/open-component-model/deps/internal/datasource/galaxy"
	"github.com/open-component-model/deps/internal/datasource/githubreleases"
	"github.com/open-component-model/deps/internal/datasource/githubrunners"
	"github.com/open-component-model/deps/internal/datasource/gitlabpackages"
	"github.com/open-component-model/deps/internal/datasource/gittags"
	"github.com/open-component-model/deps/internal/datasource/glasskubepackages"
	"github.com/open-component-model/deps/internal/datasource/goproxy"
	"github.com/open-component-model/deps/internal/datasource/gotoolchain"
	"github.com/open-component-model/deps/internal/datasource/gradleversion"
	helmds "github.com/open-component-model/deps/internal/datasource/helm"
	hexds "github.com/open-component-model/deps/internal/datasource/hex"
	"github.com/open-component-model/deps/internal/datasource/hexpmbob"
	"github.com/open-component-model/deps/internal/datasource/javaversion"
	"github.com/open-component-model/deps/internal/datasource/jenkinsplugins"
	jsrds "github.com/open-component-model/deps/internal/datasource/jsr"
	"github.com/open-component-model/deps/internal/datasource/juliaregistry"
	"github.com/open-component-model/deps/internal/datasource/kubernetesapi"
	mavends "github.com/open-component-model/deps/internal/datasource/maven"
	"github.com/open-component-model/deps/internal/datasource/nodeversion"
	npmds "github.com/open-component-model/deps/internal/datasource/npm"
	nugetds "github.com/open-component-model/deps/internal/datasource/nuget"
	"github.com/open-component-model/deps/internal/datasource/orb"
	"github.com/open-component-model/deps/internal/datasource/packagist"
	podds "github.com/open-component-model/deps/internal/datasource/pod"
	"github.com/open-component-model/deps/internal/datasource/pypi"
	"github.com/open-component-model/deps/internal/datasource/pythonversion"
	rpmds "github.com/open-component-model/deps/internal/datasource/rpm"
	"github.com/open-component-model/deps/internal/datasource/rubygems"
	"github.com/open-component-model/deps/internal/datasource/rubyversion"
	"github.com/open-component-model/deps/internal/datasource/rustversion"
	sbtds "github.com/open-component-model/deps/internal/datasource/sbt"
	"github.com/open-component-model/deps/internal/datasource/tfregistry"
	vcpkgds "github.com/open-component-model/deps/internal/datasource/vcpkg"
	"github.com/open-component-model/deps/internal/dep"
	"github.com/open-component-model/deps/internal/manager"
	"github.com/open-component-model/deps/internal/manager/actions"
	"github.com/open-component-model/deps/internal/manager/custom"
	"github.com/open-component-model/deps/internal/manager/gradlewrapper"
	"github.com/open-component-model/deps/internal/manager/mavenwrapper"
	"github.com/open-component-model/deps/internal/manager/pep621"
	"github.com/open-component-model/deps/internal/manager/pipenv"
	"github.com/open-component-model/deps/internal/manager/piprequirements"
	"github.com/open-component-model/deps/internal/manager/poetry"
	"github.com/open-component-model/deps/internal/manager/registry"
	"github.com/open-component-model/deps/internal/manager/terraform"
	"github.com/open-component-model/deps/internal/refdoc"
)

// TestManagerDocsDepTypes checks the dep type facts config derives its lists from: each dep type
// once per manager, and a Datasource column text naming its datasources; only the custom
// manager's dep types take any datasource (nil Datasources). TestDatasourceDocsComplete checks
// that the datasources (config.Datasources) are the documented ones.
func TestManagerDocsDepTypes(t *testing.T) {
	for _, m := range registry.Docs() {
		seen := map[string]bool{}
		for _, dt := range m.DepTypes {
			if seen[dt.Name] {
				t.Errorf("%s: dep type %q documented twice", m.Name, dt.Name)
			}
			seen[dt.Name] = true
			if (dt.Datasources == nil) != (m.Name == custom.Name) {
				t.Errorf("%s: dep type %q: Datasources = %v", m.Name, dt.Name, dt.Datasources)
			}
			for _, ds := range dt.Datasources {
				if dt.Datasource != "" && !strings.Contains(dt.Datasource, "`"+ds+"`") && !strings.HasPrefix(dt.Datasource, "per ") {
					t.Errorf("%s: dep type %q: the Datasource column %q does not name %s", m.Name, dt.Name, dt.Datasource, ds)
				}
			}
		}
	}
}

// TestTestdataDepsMatchDocs extracts the testdata of every manager package with the built-in
// managers of that package and checks each extracted dep against its manager's
// documentation: its dep type is documented, and its datasource is one of that dep type's
// Datasources. A file goes to the package's managers that match its path, or to all of them
// when none does (fixtures are named after their origin, e.g. ripgrep.Cargo.toml).
func TestTestdataDepsMatchDocs(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("..", "manager", "*", "testdata"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("testdata dirs = %v, %v", dirs, err)
	}
	env := manager.Env{Exists: func(string) bool { return false }}
	for _, dir := range dirs {
		pkg := "/internal/manager/" + filepath.Base(filepath.Dir(dir))
		var ms []manager.Manager
		var docs []refdoc.Manager
		for _, e := range registry.Builtin {
			m := e.New()
			rt := reflect.TypeOf(m)
			if rt.Kind() == reflect.Pointer {
				rt = rt.Elem()
			}
			if strings.HasSuffix(rt.PkgPath(), pkg) {
				ms, docs = append(ms, m), append(docs, e.Doc)
			}
		}
		if len(ms) == 0 {
			t.Errorf("%s: no built-in manager in %s", dir, pkg)
			continue
		}
		files := make([][][]dep.Dep, len(ms)) // per manager, the deps of each file it extracted
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			matched := slices.ContainsFunc(ms, func(m manager.Manager) bool { return m.Match(rel) })
			for i, m := range ms {
				if matched && !m.Match(rel) {
					continue
				}
				// Testdata holds files some or all managers of the package reject (locks, malformed files).
				if deps, err := m.Extract(rel, src, env); err == nil {
					files[i] = append(files[i], deps)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		checked := 0
		for i, m := range ms {
			if l, ok := m.(manager.Linker); ok {
				l.Link(files[i])
			}
			for _, d := range slices.Concat(files[i]...) {
				if d.Skip != "" {
					continue
				}
				checked++
				j := slices.IndexFunc(docs[i].DepTypes, func(dt refdoc.DepType) bool { return dt.Name == d.DepType })
				switch {
				case j < 0:
					t.Errorf("%s/%s:%d: %s dep %s has undocumented dep type %q", dir, d.File, d.Line, m.Name(), d.Name, d.DepType)
				case !slices.Contains(docs[i].DepTypes[j].Datasources, d.Datasource):
					t.Errorf("%s/%s:%d: %s dep %s (%s) has datasource %q, documented %v", dir, d.File, d.Line, m.Name(), d.Name, d.DepType, d.Datasource, docs[i].DepTypes[j].Datasources)
				}
			}
		}
		if checked == 0 {
			t.Errorf("%s: no dep extracted", dir)
		}
		t.Logf("%s: %d deps", dir, checked)
	}
}

// codeOf concatenates the non-test Go files of dirs, except the doc.go files holding the docs.
func codeOf(t *testing.T, dirs ...string) string {
	t.Helper()
	var b strings.Builder
	for _, dir := range dirs {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no Go files in %s: %v", dir, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") || filepath.Base(f) == "doc.go" {
				continue
			}
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			b.Write(src)
		}
	}
	return b.String()
}

// literalPrefix is the part of a documented reason before its first placeholder or quote.
func literalPrefix(reason string) string {
	if i := strings.IndexAny(reason, "<\""); i >= 0 {
		reason = reason[:i]
	}
	return strings.TrimSpace(reason)
}

func assertSkipsInCode(t *testing.T, owner string, skips []refdoc.Skip, code string) {
	t.Helper()
	for _, s := range skips {
		p := literalPrefix(s.Reason)
		if p == "" {
			t.Errorf("%s: skip %q has no literal prefix", owner, s.Reason)
			continue
		}
		if !strings.Contains(code, p) {
			t.Errorf("%s: documented skip %q (%q) is not produced by the code", owner, s.Reason, p)
		}
		if s.When == "" {
			t.Errorf("%s: skip %q has no When", owner, s.Reason)
		}
	}
}

func TestSkipDocsAreProducedByCode(t *testing.T) {
	assertSkipsInCode(t, "engine", SkipDocs, codeOf(t, ".", "../config"))
	// pkgDirs maps managers to their package directories when the name differs; kustomize,
	// gitlabci and terraform report docker.ParseRef's skips (kustomize and terraform also the
	// helm manager's chart version skips), cargo the crate datasource's
	// registry skip, the Python managers (and pre-commit, with the npm manager's) internal/pyreq's,
	// gomod the engine's and
	// internal/gotool's module path skip, pip_requirements internal/pytool's conflict skip,
	// custom the deb datasource's registry URL skip.
	pkgDirs := map[string][]string{
		actions.Name: {"actions"}, "pre-commit": {"precommit", "../pyreq", "npm"},
		"nvm": {"toolversions"}, "nodenv": {"toolversions"}, "ruby-version": {"toolversions"}, "pyenv": {"toolversions"}, "runtime-version": {"toolversions"}, "bun-version": {"toolversions"},
		"asdf": {"toolversions"}, "mise": {"toolversions"},
		"kustomize": {"kustomize", "docker", "helm"}, "gitlabci": {"gitlabci", "docker"},
		"cargo":              {"cargo", filepath.Join("..", "datasource", "crate")},
		"gomod":              {"gomod", filepath.Join("..", "engine"), filepath.Join("..", "gotool")},
		piprequirements.Name: {"piprequirements", "../pyreq", "../pytool"}, pep621.Name: {"pep621", "../pyreq"},
		poetry.Name: {"poetry", "../pyreq"}, pipenv.Name: {"pipenv", "../pyreq"}, "conda": {"conda", "../pyreq"},
		"pep723": {"pep723", "../pyreq"}, "setup-cfg": {"setupcfg", "../pyreq"}, "pip_setup": {"pipsetup", "../pyreq"},
		"homeassistant-manifest": {"homeassistant", "../pyreq"},
		terraform.Name:           {"terraform", "docker", "helm"}, terraform.VersionName: {"terraform"}, terraform.TFLintName: {"terraform"},
		terraform.TerragruntName: {"terraform"}, terraform.TerragruntVersionName: {"terraform"},
		gradlewrapper.Name: {"gradlewrapper"}, mavenwrapper.Name: {"mavenwrapper"}, "git-submodules": {"gitsubmodules"},
		"rust-toolchain":      {"rusttoolchain"},
		"devcontainer":        {"devcontainer", "docker", "toolversions"},
		"bitbucket-pipelines": {"bitbucketpipelines", "docker"}, "woodpecker": {"woodpecker", "docker"}, "droneci": {"droneci", "docker"},
		"circleci": {"circleci", "docker"}, "azure-pipelines": {"azurepipelines", "docker"}, "travis": {"travis", "toolversions"}, "buildkite": {"buildkite", "docker"}, "tekton": {"tekton", "docker"},
		"crow": {"woodpecker", "docker"}, "cloudbuild": {"cloudbuild", "docker"}, "velaci": {"velaci", "docker"},
		"bazel-module": {"bazel"}, "bazelisk": {"bazel"}, "scalafmt": {"sbt"}, "kotlin-script": {"kotlinscript"}, "leiningen": {"clojure"}, "deps-edn": {"clojure"}, "cake": {"nuget"}, "mix": {"beam"}, "gleam": {"beam"}, "cocoapods": {"bundler"}, "deno": {"deno", "npm"}, "jsonnet-bundler": {"jsonnetbundler"},
		"custom":  {"custom", filepath.Join("..", "datasource", "deb")},
		"ansible": {"ansible", "docker"}, "ansible-galaxy": {"ansible", "../pyreq"},
		"quadlet": {"quadlet", "docker"}, "crossplane": {"crossplane", "docker"},
		"deps-config": {"depsconfig"},
	}
	for _, m := range registry.Docs() {
		dirs, ok := pkgDirs[m.Name]
		if !ok {
			dirs = []string{m.Name}
		}
		for i, d := range dirs {
			dirs[i] = filepath.Join("..", "manager", d)
		}
		assertSkipsInCode(t, m.Name, m.Skips, codeOf(t, dirs...))
	}
}

func TestManagerDocsComplete(t *testing.T) {
	for _, m := range registry.Docs() {
		if m.Name == "" || m.Summary == "" || len(m.Files) == 0 || len(m.DepTypes) == 0 {
			t.Errorf("manager doc %q lacks Name, Summary, Files or DepTypes", m.Name)
		}
		for _, dt := range m.DepTypes {
			if dt.What == "" || dt.Datasource == "" && len(dt.Datasources) == 0 || dt.Versioning == "" {
				t.Errorf("%s: dep type %q lacks What, Datasource or Versioning", m.Name, dt.Name)
			}
		}
		for _, s := range m.Sections {
			if s.Title == "" || s.Body == "" && len(s.Items) == 0 {
				t.Errorf("%s: empty section %q", m.Name, s.Title)
			}
		}
	}
}

func TestDatasourceDocsComplete(t *testing.T) {
	docs := []refdoc.Datasource{gittags.Doc, gittags.RefsDoc, githubreleases.Doc, githubrunners.Doc, kubernetesapi.Doc, forge.GitLabReleasesDoc, forge.GitLabTagsDoc, forge.GiteaReleasesDoc, forge.GiteaTagsDoc, forge.ForgejoReleasesDoc, forge.ForgejoTagsDoc, goproxy.Doc, gotoolchain.Doc, dockerds.Doc, npmds.Doc, nodeversion.Doc, helmds.Doc, crate.Doc, pypi.Doc, pythonversion.Doc, condads.Doc, tfregistry.ProviderDoc, tfregistry.ModuleDoc, mavends.Doc, gradleversion.Doc, rubygems.Doc, rubyversion.Doc, rustversion.Doc, orb.Doc, azuretasks.Doc, bitriseds.Doc, vcpkgds.Doc, elmpackage.Doc, gitlabpackages.Doc, packagist.Doc, juliaregistry.Doc, bazelds.Doc, nugetds.Doc, dotnetversion.Doc, galaxy.Doc, galaxy.CollectionDoc, rpmds.Doc, apkds.Doc, debds.Doc, endoflife.Doc, sbtds.PackageDoc, sbtds.PluginDoc, dart.Doc, dartversion.Doc, flutterversion.Doc, hexds.Doc, hexpmbob.Doc, jsrds.Doc, denods.Doc, customds.Doc, artifactory.Doc}
	docs = append(docs, javaversion.Doc, glasskubepackages.Doc, clojureds.Doc, jenkinsplugins.Doc, podds.Doc)
	var names []string
	for _, d := range docs {
		if d.Name == "" || d.NameForm == "" || d.Endpoints == "" || d.Auth == "" || d.ReleaseTimes == "" {
			t.Errorf("datasource doc %q has an empty table field: %+v", d.Name, d)
		}
		names = append(names, d.Name)
	}
	want := append(slices.Clone(config.Datasources), config.CustomDatasourcePrefix+"<name>")
	slices.Sort(names)
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("datasource doc names = %v, want %v", names, want)
	}
}
