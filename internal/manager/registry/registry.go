// Package registry lists the managers deps ships: per manager its reference documentation
// (name, dep types and the datasources of each dep type, as every manager package declares
// them) and its constructor. It is the single source of the manager, dep type and datasource
// names config validates and the configuration schema offers, and of the managers
// engine.Managers constructs.
package registry

import (
	"github.com/open-component-model/deps/internal/manager"
	"github.com/open-component-model/deps/internal/manager/actions"
	"github.com/open-component-model/deps/internal/manager/ansible"
	"github.com/open-component-model/deps/internal/manager/ant"
	"github.com/open-component-model/deps/internal/manager/azurepipelines"
	"github.com/open-component-model/deps/internal/manager/bazel"
	"github.com/open-component-model/deps/internal/manager/beam"
	"github.com/open-component-model/deps/internal/manager/bitbucketpipelines"
	"github.com/open-component-model/deps/internal/manager/bitrise"
	"github.com/open-component-model/deps/internal/manager/buildkite"
	"github.com/open-component-model/deps/internal/manager/bundler"
	"github.com/open-component-model/deps/internal/manager/cargo"
	"github.com/open-component-model/deps/internal/manager/circleci"
	"github.com/open-component-model/deps/internal/manager/clojure"
	"github.com/open-component-model/deps/internal/manager/cloudbuild"
	"github.com/open-component-model/deps/internal/manager/composer"
	"github.com/open-component-model/deps/internal/manager/conda"
	"github.com/open-component-model/deps/internal/manager/copier"
	"github.com/open-component-model/deps/internal/manager/crossplane"
	"github.com/open-component-model/deps/internal/manager/custom/customdoc"
	"github.com/open-component-model/deps/internal/manager/deno"
	"github.com/open-component-model/deps/internal/manager/depsconfig"
	"github.com/open-component-model/deps/internal/manager/devcontainer"
	"github.com/open-component-model/deps/internal/manager/docker"
	"github.com/open-component-model/deps/internal/manager/droneci"
	"github.com/open-component-model/deps/internal/manager/elm"
	"github.com/open-component-model/deps/internal/manager/fvm"
	"github.com/open-component-model/deps/internal/manager/gitlabci"
	"github.com/open-component-model/deps/internal/manager/gitsubmodules"
	"github.com/open-component-model/deps/internal/manager/glasskube"
	"github.com/open-component-model/deps/internal/manager/gomod"
	"github.com/open-component-model/deps/internal/manager/gradle"
	"github.com/open-component-model/deps/internal/manager/gradlewrapper"
	"github.com/open-component-model/deps/internal/manager/helm"
	"github.com/open-component-model/deps/internal/manager/homeassistant"
	"github.com/open-component-model/deps/internal/manager/homebrew"
	"github.com/open-component-model/deps/internal/manager/jenkins"
	"github.com/open-component-model/deps/internal/manager/jsonnetbundler"
	"github.com/open-component-model/deps/internal/manager/julia"
	"github.com/open-component-model/deps/internal/manager/kotlinscript"
	"github.com/open-component-model/deps/internal/manager/kubernetes"
	"github.com/open-component-model/deps/internal/manager/kustomize"
	"github.com/open-component-model/deps/internal/manager/maven"
	"github.com/open-component-model/deps/internal/manager/mavenwrapper"
	"github.com/open-component-model/deps/internal/manager/mint"
	"github.com/open-component-model/deps/internal/manager/nix"
	"github.com/open-component-model/deps/internal/manager/npm"
	"github.com/open-component-model/deps/internal/manager/nuget"
	"github.com/open-component-model/deps/internal/manager/ocb"
	"github.com/open-component-model/deps/internal/manager/osgi"
	"github.com/open-component-model/deps/internal/manager/paket"
	"github.com/open-component-model/deps/internal/manager/pep621"
	"github.com/open-component-model/deps/internal/manager/pep723"
	"github.com/open-component-model/deps/internal/manager/pipenv"
	"github.com/open-component-model/deps/internal/manager/piprequirements"
	"github.com/open-component-model/deps/internal/manager/pipsetup"
	"github.com/open-component-model/deps/internal/manager/poetry"
	"github.com/open-component-model/deps/internal/manager/precommit"
	"github.com/open-component-model/deps/internal/manager/pub"
	"github.com/open-component-model/deps/internal/manager/quadlet"
	"github.com/open-component-model/deps/internal/manager/rusttoolchain"
	"github.com/open-component-model/deps/internal/manager/sbt"
	"github.com/open-component-model/deps/internal/manager/setupcfg"
	"github.com/open-component-model/deps/internal/manager/smithy"
	"github.com/open-component-model/deps/internal/manager/swift"
	"github.com/open-component-model/deps/internal/manager/tekton"
	"github.com/open-component-model/deps/internal/manager/terraform"
	"github.com/open-component-model/deps/internal/manager/toolversions"
	"github.com/open-component-model/deps/internal/manager/travis"
	"github.com/open-component-model/deps/internal/manager/vcpkg"
	"github.com/open-component-model/deps/internal/manager/velaci"
	"github.com/open-component-model/deps/internal/manager/woodpecker"
	"github.com/open-component-model/deps/internal/manager/xcodegen"
	"github.com/open-component-model/deps/internal/refdoc"
)

// Entry is one built-in manager: its reference documentation and its constructor, whose
// manager's Name is Doc.Name.
type Entry struct {
	Doc refdoc.Manager
	New func() manager.Manager
}

// Builtin are the built-in managers in discovery order. The custom manager is not among
// them: it is constructed from the configuration (custom.New) and discovered last.
var Builtin = []Entry{
	{actions.Doc, actions.New},
	{gomod.Doc, gomod.New},
	{docker.Doc, docker.New},
	{npm.Doc, npm.New},
	{helm.Doc, helm.New},
	{kustomize.Doc, kustomize.New},
	{kubernetes.Doc, kubernetes.New},
	{precommit.Doc, precommit.New},
	{gitlabci.Doc, gitlabci.New},
	{toolversions.DocNvm, toolversions.NewNvm},
	{toolversions.DocNodenv, toolversions.NewNodenv},
	{toolversions.DocAsdf, toolversions.NewAsdf},
	{toolversions.DocMise, toolversions.NewMise},
	{cargo.Doc, cargo.New},
	{piprequirements.Doc, piprequirements.New},
	{pep621.Doc, pep621.New},
	{pep723.Doc, pep723.New},
	{setupcfg.Doc, setupcfg.New},
	{pipsetup.Doc, pipsetup.New},
	{poetry.Doc, poetry.New},
	{pipenv.Doc, pipenv.New},
	{homeassistant.Doc, homeassistant.New},
	{conda.Doc, conda.New},
	{terraform.Doc, terraform.New},
	{terraform.VersionDoc, terraform.NewVersion},
	{terraform.TerragruntVersionDoc, terraform.NewTerragruntVersion},
	{terraform.TFLintDoc, terraform.NewTFLint},
	{terraform.TerragruntDoc, terraform.NewTerragrunt},
	{maven.Doc, maven.New},
	{gradle.Doc, gradle.New},
	{gradlewrapper.Doc, gradlewrapper.New},
	{mavenwrapper.Doc, mavenwrapper.New},
	{homebrew.Doc, homebrew.New},
	{swift.Doc, swift.New},
	{mint.Doc, mint.New},
	{xcodegen.Doc, xcodegen.New},
	{bundler.Doc, bundler.New},
	{bundler.CocoaPodsDoc, bundler.NewCocoaPods},
	{toolversions.DocRubyVersion, toolversions.NewRubyVersion},
	{toolversions.DocPyenv, toolversions.NewPyenv},
	{toolversions.DocRuntimeVersion, toolversions.NewRuntimeVersion},
	{toolversions.DocBunVersion, toolversions.NewBunVersion},
	{gitsubmodules.Doc, gitsubmodules.New},
	{rusttoolchain.Doc, rusttoolchain.New},
	{devcontainer.Doc, devcontainer.New},
	{bitbucketpipelines.Doc, bitbucketpipelines.New},
	{woodpecker.Doc, woodpecker.New},
	{droneci.Doc, droneci.New},
	{circleci.Doc, circleci.New},
	{azurepipelines.Doc, azurepipelines.New},
	{cloudbuild.Doc, cloudbuild.New},
	{velaci.Doc, velaci.New},
	{woodpecker.CrowDoc, woodpecker.NewCrow},
	{travis.Doc, travis.New},
	{buildkite.Doc, buildkite.New},
	{bitrise.Doc, bitrise.New},
	{vcpkg.Doc, vcpkg.New},
	{elm.Doc, elm.New},
	{composer.Doc, composer.New},
	{julia.Doc, julia.New},
	{bazel.Doc, bazel.New},
	{bazel.BazeliskDoc, bazel.NewBazelisk},
	{nuget.Doc, nuget.New},
	{nuget.CakeDoc, nuget.NewCake},
	{paket.Doc, paket.New},
	{ansible.GalaxyDoc, ansible.NewGalaxy},
	{ansible.Doc, ansible.New},
	{sbt.Doc, sbt.New},
	{sbt.ScalafmtDoc, sbt.NewScalafmt},
	{osgi.Doc, osgi.New},
	{smithy.Doc, smithy.New},
	{kotlinscript.Doc, kotlinscript.New},
	{clojure.LeiningenDoc, clojure.NewLeiningen},
	{clojure.DepsEdnDoc, clojure.NewDepsEdn},
	{ant.Doc, ant.New},
	{pub.Doc, pub.New},
	{fvm.Doc, fvm.New},
	{beam.DocMix, beam.NewMix},
	{beam.DocGleam, beam.NewGleam},
	{nix.Doc, nix.New},
	{quadlet.Doc, quadlet.New},
	{crossplane.Doc, crossplane.New},
	{tekton.Doc, tekton.New},
	{glasskube.Doc, glasskube.New},
	{jenkins.Doc, jenkins.New},
	{depsconfig.Doc, depsconfig.New},
	{ocb.Doc, ocb.New},
	{deno.Doc, deno.New},
	{jsonnetbundler.Doc, jsonnetbundler.New},
	{copier.Doc, copier.New},
}

// Docs returns the reference documentation of the built-in managers and the custom manager,
// in discovery order.
func Docs() []refdoc.Manager {
	out := make([]refdoc.Manager, 0, len(Builtin)+1)
	for _, e := range Builtin {
		out = append(out, e.Doc)
	}
	return append(out, customdoc.Doc)
}
