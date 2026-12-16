// Package githubrunners lists the GitHub-hosted runner images (`ubuntu-24.04`, `macos-15`,
// `windows-2025`) from a table kept in the code, as Renovate's github-runners datasource does.
package githubrunners

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/open-component-model/deps/internal/datasource"
	"github.com/open-component-model/deps/internal/dep"
)

// Name is the datasource name (Renovate's).
const Name = "github-runners"

// SourceURL is the repository the runner images are built from.
const SourceURL = "https://github.com/actions/runner-images"

// announcement is a GitHub changelog post that made runner labels generally available: day is
// the date of the post, labels the `runs-on` labels it names.
type announcement struct {
	day    string
	labels []string
}

// announcements are the GitHub-hosted runner labels by the changelog post that made them
// generally available, oldest first; each comment names the post, under
// https://github.blog/changelog/. A label's release time is the post's day.
var announcements = []announcement{
	// The images GitHub Actions shipped with when it became generally available
	// (2019-11-13-github-actions-is-generally-available).
	{"2019-11-13", []string{"ubuntu-16.04", "ubuntu-18.04", "windows-2016", "windows-2019", "macos-10.15"}},
	// 2020-10-29-github-actions-ubuntu-latest-workflows-will-use-ubuntu-20-04: out of preview.
	{"2020-10-29", []string{"ubuntu-20.04"}},
	// 2021-08-16-github-actions-macos-11-big-sur-is-generally-available-on-github-hosted-runners
	{"2021-08-16", []string{"macos-11"}},
	// 2021-11-16-github-actions-windows-server-2022-with-visual-studio-2022-is-now-generally-available-on-github-hosted-runners
	{"2021-11-16", []string{"windows-2022"}},
	// 2022-06-13-github-actions-macos-12-for-github-hosted-runners-is-now-generally-available
	{"2022-06-13", []string{"macos-12"}},
	// 2022-08-09-github-actions-ubuntu-22-04-is-now-generally-available-on-github-hosted-runners
	{"2022-08-09", []string{"ubuntu-22.04"}},
	// 2023-10-02-github-actions-apple-silicon-m1-macos-runners-are-now-available-in-public-beta
	// is the first post naming macos-12-large; no post announces it generally available.
	{"2023-10-02", []string{"macos-12-large"}},
	// 2024-01-30-github-actions-macos-14-sonoma-is-now-available: "macOS 13 is now generally
	// available under the macos-13 label".
	{"2024-01-30", []string{"macos-13", "macos-13-large", "macos-13-xlarge"}},
	// 2024-04-01-macos-14-sonoma-is-generally-available-and-the-latest-macos-runner-image
	{"2024-04-01", []string{"macos-14", "macos-14-large", "macos-14-xlarge"}},
	// 2024-09-25-actions-new-images-and-ubuntu-latest-changes
	{"2024-09-25", []string{"ubuntu-24.04"}},
	// 2025-04-10-github-actions-macos-15-and-windows-2025-images-are-now-generally-available
	{"2025-04-10", []string{"macos-15", "macos-15-large", "macos-15-xlarge", "windows-2025"}},
	// 2025-08-07-arm64-hosted-runners-for-public-repositories-are-now-generally-available
	{"2025-08-07", []string{"ubuntu-22.04-arm", "ubuntu-24.04-arm", "windows-11-arm"}},
	// 2025-09-19-github-actions-macos-13-runner-image-is-closing-down adds macos-15-intel.
	{"2025-09-19", []string{"macos-15-intel"}},
	// 2026-02-26-macos-26-is-now-generally-available-for-github-hosted-runners
	{"2026-02-26", []string{"macos-26", "macos-26-intel", "macos-26-large", "macos-26-xlarge"}},
	// 2026-09-17-ubuntu-26-generally-available-and-latest-migration
	{"2026-09-17", []string{"ubuntu-26.04", "ubuntu-26.04-arm"}},
	// 2026-10-15-xcode-27-runner-image-generally-available
	{"2026-10-15", []string{"xcode-27", "xcode-27-xlarge"}},
}

// retired are the labels of images GitHub retired, which the "Available Images" of the
// runner-images readme (SourceURL) no longer lists. macos-14 went last, on 2026-11-02
// (2026-10-01-github-actions-macos-14-runner-image-retirement).
var retired = map[string]bool{
	"ubuntu-16.04": true, "ubuntu-18.04": true, "ubuntu-20.04": true,
	"windows-2016": true, "windows-2019": true,
	"macos-10.15": true, "macos-11": true, "macos-12": true, "macos-12-large": true,
	"macos-13": true, "macos-13-large": true, "macos-13-xlarge": true,
	"macos-14": true, "macos-14-large": true, "macos-14-xlarge": true,
}

// image is one runner image version of a runner name, with the day it became generally
// available.
type image struct {
	version    string
	released   string
	deprecated bool
}

// images are the announced labels by runner name (the label before the first "-"). Aliases
// of another image (`windows-2025-vs2026`, `windows-11-vs2026-arm`) and `ubuntu-slim`, which
// has no version, are no image versions.
var images = func() map[string][]image {
	m := map[string][]image{}
	for _, a := range announcements {
		for _, label := range a.labels {
			name, version, _ := strings.Cut(label, "-")
			m[name] = append(m[name], image{version: version, released: a.day, deprecated: retired[label]})
		}
	}
	return m
}()

// releases are the images that are not deprecated, by runner name: updates never move to a
// deprecated image, and every deprecated one is older than a supported image of its line.
var releases = func() map[string][]datasource.Release {
	m := make(map[string][]datasource.Release, len(images))
	for name, imgs := range images {
		rels := make([]datasource.Release, 0, len(imgs))
		for _, img := range imgs {
			if !img.deprecated {
				rels = append(rels, datasource.Release{Version: img.version})
			}
		}
		m[name] = rels
	}
	return m
}()

// lookup returns the image version of runner name, false if the table has none.
func lookup(name, version string) (image, bool) {
	for _, img := range images[name] {
		if img.version == version {
			return img, true
		}
	}
	return image{}, false
}

// Known reports whether `<name>-<version>` is a GitHub-hosted runner label: a version in
// the table, or `latest`.
func Known(name, version string) bool {
	if _, ok := images[name]; !ok {
		return false
	}
	if version == "latest" {
		return true
	}
	_, ok := lookup(name, version)
	return ok
}

// Source is the github-runners datasource; it makes no request.
type Source struct{}

// New returns the github-runners datasource.
func New() Source { return Source{} }

// Releases returns the images of runner d.Name that are not deprecated.
func (Source) Releases(_ context.Context, d dep.Dep, _ string) ([]datasource.Release, error) {
	rels, ok := releases[d.Name]
	if !ok {
		return nil, fmt.Errorf("%s: unknown runner %q", Name, d.Name)
	}
	return rels, nil
}

// ReleaseTime implements datasource.Timer with the day GitHub announced the image generally
// available; zero when the table has no such image.
func (Source) ReleaseTime(_ context.Context, d dep.Dep, version string) (time.Time, error) {
	img, ok := lookup(d.Name, version)
	if !ok {
		return time.Time{}, nil
	}
	return time.Parse(time.DateOnly, img.released)
}

// Deprecation implements datasource.DeprecationSource for a deprecated image.
func (Source) Deprecation(d dep.Dep, version string) string {
	if img, ok := lookup(d.Name, version); ok && img.deprecated {
		return "runner image " + d.Name + "-" + version + " deprecated"
	}
	return ""
}

// Digest is unsupported: runner labels have no digests.
func (Source) Digest(_ context.Context, d dep.Dep, _ string) (string, error) {
	return "", datasource.UnsupportedDigest(Name, d)
}
