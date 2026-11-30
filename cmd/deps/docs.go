package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/open-component-model/deps/internal/config"
	"github.com/open-component-model/deps/internal/datasource"
	apkds "github.com/open-component-model/deps/internal/datasource/apk"
	"github.com/open-component-model/deps/internal/datasource/artifactory"
	"github.com/open-component-model/deps/internal/datasource/azuretasks"
	bazelds "github.com/open-component-model/deps/internal/datasource/bazel"
	bitriseds "github.com/open-component-model/deps/internal/datasource/bitrise"
	"github.com/open-component-model/deps/internal/datasource/checksum"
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
	forgeds "github.com/open-component-model/deps/internal/datasource/forge"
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
	"github.com/open-component-model/deps/internal/datasource/osv"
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
	"github.com/open-component-model/deps/internal/docgen"
	"github.com/open-component-model/deps/internal/engine"
	"github.com/open-component-model/deps/internal/manager/registry"
	"github.com/open-component-model/deps/internal/refdoc"
	"github.com/open-component-model/deps/internal/releasenotes"
)

// newDocs is the hidden maintainer command behind `task docs`: it regenerates the reference
// documentation and the committed schema.
func newDocs() *cli.Command {
	var out, schemaPath, actionPath string
	return &cli.Command{
		Name:         "docs",
		Usage:        "Generate the reference documentation and deps.schema.json",
		Hidden:       true,
		ArgValidator: noArgs,
		Action: func(_ context.Context, cmd *cli.Command) error {
			return writeDocs(cmd.Root(), out, schemaPath, actionPath)
		},
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "out", Value: "docs/reference", Destination: &out, Usage: "directory of the generated markdown files"},
			&cli.StringFlag{Name: "schema", Value: "deps.schema.json", Destination: &schemaPath, Usage: "path of the generated JSON Schema"},
			&cli.StringFlag{Name: "action", Value: "action.yml", Destination: &actionPath, Usage: "action.yml to document"},
		},
	}
}

// writeDocs writes configuration.md, cli.md, action.md, managers.md and renovate-options.md to
// out and the schema to schemaPath. root is the running command tree: it has the built-in
// completion command, which urfave/cli adds at run time.
func writeDocs(root *cli.Command, out, schemaPath, actionPath string) error {
	schema, err := configSchema()
	if err != nil {
		return err
	}
	s, err := reflectConfig()
	if err != nil {
		return err
	}
	cfg, err := docgen.Config(s)
	if err != nil {
		return fmt.Errorf("configuration.md: %w", err)
	}
	fillAllHelp(root)
	cliRef, err := docgen.CLI(root)
	if err != nil {
		return fmt.Errorf("cli.md: %w", err)
	}
	src, err := os.ReadFile(actionPath)
	if err != nil {
		return err
	}
	action, err := docgen.Action(src, actionIntro, actionUsages)
	if err != nil {
		return fmt.Errorf("action.md: %w", err)
	}
	managers, err := docgen.Managers(managersInput())
	if err != nil {
		return fmt.Errorf("managers.md: %w", err)
	}
	rows := make([]docgen.RenovateRow, 0, len(config.RenovateOptions))
	for _, o := range config.RenovateOptions {
		renovate, deps := o.Columns()
		rows = append(rows, docgen.RenovateRow{Renovate: renovate, Deps: deps})
	}
	renovate, err := docgen.RenovateOptions(renovateIntro, rows)
	if err != nil {
		return fmt.Errorf("renovate-options.md: %w", err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	files := map[string][]byte{
		schemaPath:                                schema,
		filepath.Join(out, "configuration.md"):    cfg,
		filepath.Join(out, "cli.md"):              cliRef,
		filepath.Join(out, "action.md"):           action,
		filepath.Join(out, "managers.md"):         managers,
		filepath.Join(out, "renovate-options.md"): renovate,
	}
	for p, b := range files {
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// renovateIntro opens the Renovate option mapping (config.RenovateOptions).
const renovateIntro = "Renovate's options and their `.deps.yaml` equivalents. `deps migrate`, `deps init --from-renovate` and " +
	"`--renovate` translate a Renovate config by this mapping, see [Migrating from Renovate](../migrating-from-renovate.md). " +
	"A Renovate option left in `.deps.yaml` is an unknown key, and the error names its deps equivalent, for example " +
	"`.deps.yaml:3:5: rules[0].matchPackageNames: unknown key (Renovate's matchPackageNames is names here)`."

// actionIntro describes what the composite action does; the inputs come from action.yml.
const actionIntro = "The composite action in the repository root downloads the release archive `deps_linux_<arch>.tar.xz` " +
	"for the runner (releases up to v0.6.0: the bare binary `deps_linux_<arch>`), verifies it against the release's " +
	"`checksums.txt` with `sha256sum`, extracts the static `deps` binary (`tar -xJ`, so the runner needs `xz`), prints " +
	"`deps version`, and runs `deps <args>` with `DEPS_TOKEN` set to the `token` input. Go is not needed. The same " +
	"`action.yml` works unchanged on GitHub Actions and on Gitea and Forgejo Actions.\n\n" +
	"The version is resolved first. With `cache: true` (the default) a binary of that version is reused instead of " +
	"downloaded: from the runner's tool cache (`$RUNNER_TOOL_CACHE/deps/<version>/<arch>`, kept between jobs on " +
	"self-hosted runners), else from the forge's Actions cache (`actions/cache/restore`, key `deps-<version>-linux-<arch>`; " +
	"GitHub's cache service and the Gitea/Forgejo runner cache server). A cached binary runs only if its sha256 matches the " +
	"checksum recorded next to it (`deps.sha256`) when it was installed from the verified download; otherwise it is " +
	"downloaded again. After a download the binary is saved to the Actions cache.\n\n" +
	"Only linux/amd64 and linux/arm64 runners are supported; on any other OS or architecture the first step fails with " +
	"`deps: unsupported runner <os>/<arch>; only linux/amd64 and linux/arm64 are released`. Pin a release tag (`@v0.1.0`) so " +
	"runs are reproducible; a ref that is not a release tag (`@main`) downloads the latest release.\n\n" +
	"Complete workflows, tokens and permissions are described in [Running deps in CI](../ci.md); the arguments in " +
	"the [CLI reference](cli.md)."

// actionUsages are the snippets of the action reference.
var actionUsages = []docgen.ActionUsage{
	{
		Title: "GitHub",
		Uses:  "open-component-model/deps@vX.Y.Z",
	},
	{
		Title: "Gitea and Forgejo",
		Note: "Use the full URL: a short `open-component-model/deps@…` is resolved against the instance's `DEFAULT_ACTIONS_URL`, " +
			"which is github.com by default.",
		Uses: "https://github.com/open-component-model/deps@vX.Y.Z",
	},
}

// ecosystemsTable is the ecosystem overview of managers.md: one row per ecosystem, with the
// manifests it reads and the lockfiles it refreshes. The README links here instead of repeating it.
//
//go:embed ecosystems.md
var ecosystemsTable string

// managersIntro opens the managers and datasources reference.
const managersIntro = "A **manager** finds dependencies in files and edits them. It records byte spans, and an update " +
	"replaces only those bytes, so files are never reformatted. A **datasource** lists the available versions of a dep.\n\n" +
	"Every discovered file goes to every manager whose file pattern matches. Discovery always prunes `.git`, " +
	"`node_modules`, `vendor` and `testdata`, plus anything matched by [`ignorePaths`](configuration.md#ignorepaths).\n\n" +
	"The tables give the dep types (for [`rules[].depTypes`](configuration.md#rulesdeptypes)) and skip reasons. Skip " +
	"reasons are exact strings, shown by `deps plan --show-skipped` as `skip    <file>:<line>  <name>  <reason>`."

// datasourceDocs documents the datasources newSession registers, in table order.
func datasourceDocs() []refdoc.Datasource {
	return []refdoc.Datasource{
		gittags.Doc, gittags.RefsDoc, githubreleases.Doc, githubrunners.Doc, kubernetesapi.Doc, forgeds.GitLabReleasesDoc, forgeds.GitLabTagsDoc, forgeds.GiteaReleasesDoc, forgeds.GiteaTagsDoc, forgeds.ForgejoReleasesDoc, forgeds.ForgejoTagsDoc, goproxy.Doc, gotoolchain.Doc, dockerds.Doc, npmds.Doc, nodeversion.Doc, helmds.Doc, crate.Doc, pypi.Doc, pythonversion.Doc, condads.Doc, tfregistry.ProviderDoc, tfregistry.ModuleDoc, mavends.Doc, gradleversion.Doc, rubygems.Doc, rubyversion.Doc, rustversion.Doc, orb.Doc, azuretasks.Doc, bitriseds.Doc, vcpkgds.Doc, elmpackage.Doc, gitlabpackages.Doc, packagist.Doc, juliaregistry.Doc, bazelds.Doc, nugetds.Doc, dotnetversion.Doc, galaxy.Doc, galaxy.CollectionDoc, rpmds.Doc, apkds.Doc, debds.Doc, artifactory.Doc, endoflife.Doc, sbtds.PackageDoc, sbtds.PluginDoc, dart.Doc, dartversion.Doc, flutterversion.Doc, hexds.Doc, hexpmbob.Doc, jsrds.Doc, denods.Doc, customds.Doc,
		javaversion.Doc, glasskubepackages.Doc, clojureds.Doc, jenkinsplugins.Doc, podds.Doc,
	}
}

func managersInput() docgen.ManagersInput {
	return docgen.ManagersInput{
		Intro:          managersIntro + "\n\n" + strings.TrimSpace(ecosystemsTable),
		Skips:          engine.SkipDocs,
		Managers:       registry.Docs(),
		Datasources:    datasourceDocs(),
		Aliases:        config.DatasourceAliases,
		Shared:         datasource.Overview,
		Notes:          []refdoc.Section{osv.Doc, checksum.Doc, releasenotes.Doc},
		IgnoredDefault: config.IgnoredByDefault,
	}
}
