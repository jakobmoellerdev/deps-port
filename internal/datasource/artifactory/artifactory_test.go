package artifactory

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/open-component-model/deps/internal/datasource"
	"github.com/open-component-model/deps/internal/dep"
	"github.com/open-component-model/deps/internal/httpx"
	"github.com/open-component-model/deps/internal/platform"
)

// Fixtures:
//   - testdata/version-folders.html: the listing of a folder per version, fetched 2026-12-16
//     from https://releases.jfrog.io/artifactory/jfrog-mc/compose/
//   - testdata/version-files.html: the listing of a file per version (and a checksum file) in
//     the same layout, with an `Artifactory/<version> Server` footer.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func versions(rels []datasource.Release) []string {
	out := make([]string, len(rels))
	for i, r := range rels {
		out[i] = r.Version
	}
	return out
}

// server serves path → body; other paths are 404. It counts requests.
func server(t *testing.T, pages map[string][]byte) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		b, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func TestReleasesFolders(t *testing.T) {
	srv, n := server(t, map[string][]byte{"/artifactory/jfrog-mc/compose/": fixture(t, "version-folders.html")})
	s := New(srv.Client(), nil, nil)
	d := dep.Dep{Name: "compose", Source: srv.URL + "/artifactory/jfrog-mc", Datasource: Name}
	rels, err := s.Releases(t.Context(), d, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"4.2.0", "4.3.2", "4.4.0", "4.4.1", "4.4.2", "4.5.0", "4.6.1", "4.6.2", "4.6.3", "4.6.5", "4.7.10", "4.7.11",
		"4.7.13", "4.7.14", "4.7.15", "4.7.16", "4.7.2", "4.7.3", "4.7.4", "4.7.5", "4.7.7", "4.7.8", "4.7.9",
	}
	if got := versions(rels); !slices.Equal(got, want) {
		t.Fatalf("versions = %v, want %v", got, want)
	}
	tm, err := s.ReleaseTime(t.Context(), d, "4.7.16")
	if err != nil || !tm.Equal(time.Date(2021, 10, 4, 11, 27, 0, 0, time.UTC)) {
		t.Fatalf("ReleaseTime = %v, %v", tm, err)
	}
	if tm, _ := s.ReleaseTime(t.Context(), d, "9.9.9"); !tm.IsZero() {
		t.Fatalf("unknown version time = %v", tm)
	}
	if n.Load() != 1 {
		t.Fatalf("requests = %d, want 1", n.Load())
	}
	if _, err := s.Digest(t.Context(), d, "4.2.0"); err == nil {
		t.Fatal("Digest: want error")
	}
}

func TestReleasesFilesFullURL(t *testing.T) {
	srv, _ := server(t, map[string][]byte{"/artifactory/tools-generic/kubeconform/": fixture(t, "version-files.html")})
	s := New(srv.Client(), nil, nil)
	d := dep.Dep{Name: srv.URL + "/artifactory/tools-generic/kubeconform", Datasource: Name}
	rels, err := s.Releases(t.Context(), d, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"kubeconform-0.6.4.tar.gz", "kubeconform-0.6.6.tar.gz", "kubeconform-0.6.7.tar.gz", "kubeconform-0.7.0.tar.gz", "checksums.txt"}
	if got := versions(rels); !slices.Equal(got, want) {
		t.Fatalf("versions = %v, want %v", got, want)
	}
	tm, _ := s.ReleaseTime(t.Context(), d, "kubeconform-0.7.0.tar.gz")
	if !tm.Equal(time.Date(2025, 3, 11, 7, 58, 0, 0, time.UTC)) {
		t.Fatalf("ReleaseTime = %v", tm)
	}
}

func TestReleasesMergesRegistries(t *testing.T) {
	srv, _ := server(t, map[string][]byte{
		"/a/p/": []byte(`<pre><a href="../">../</a>
<a href="3.4.0/">3.4.0/</a>  09-Feb-2023 13:41    -
<a href="3.5.0/">3.5.0/</a>  17-May-2023 06:12    -</pre>`),
		"/b/p/": []byte(`<pre><a href="3.5.0/">3.5.0/</a>  28-Apr-2023 22:30    -
<a href="4.0.0/">4.0.0/</a>  2024-01-15 10:45    -
<a href="x&amp;y">x&amp;y</a></pre>`),
	})
	s := New(srv.Client(), nil, nil)
	d := dep.Dep{Name: "/p/", Source: srv.URL + "/missing " + srv.URL + "/a/ " + srv.URL + "/b", Datasource: Name}
	rels, err := s.Releases(t.Context(), d, "")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := versions(rels), []string{"3.4.0", "3.5.0", "4.0.0", "x&y"}; !slices.Equal(got, want) {
		t.Fatalf("versions = %v, want %v", got, want)
	}
	for v, want := range map[string]time.Time{
		"3.5.0": time.Date(2023, 5, 17, 6, 12, 0, 0, time.UTC), // first registry wins
		"4.0.0": time.Date(2024, 1, 15, 10, 45, 0, 0, time.UTC),
		"x&y":   {},
	} {
		if tm, _ := s.ReleaseTime(t.Context(), d, v); !tm.Equal(want) {
			t.Errorf("ReleaseTime(%s) = %v, want %v", v, tm, want)
		}
	}
}

func TestReleasesErrors(t *testing.T) {
	srv, _ := server(t, map[string][]byte{"/empty/p/": []byte("<html><a href=\"../\">../</a> <a href=\"..\">..</a></html>")})
	s := New(srv.Client(), nil, nil)
	for name, d := range map[string]dep.Dep{
		"HTTP 404":       {Name: "p", Source: srv.URL + "/missing"},
		"no versions":    {Name: "p", Source: srv.URL + "/empty"},
		"no versions in": {Name: "p", Source: srv.URL + "/missing " + srv.URL + "/empty"},
		"unsupported":    {Name: "ftp://x/p"},
		"invalid URL":    {Name: "http://[::1/p"},
	} {
		_, err := s.Releases(t.Context(), d, "")
		if err == nil {
			t.Errorf("%s: want error", name)
			continue
		}
		if name != "unsupported" && name != "invalid URL" && !strings.Contains(err.Error(), name) {
			t.Errorf("%s: err = %v", name, err)
		}
		if _, err := s.ReleaseTime(t.Context(), d, "1"); err == nil {
			t.Errorf("%s: ReleaseTime: want error", name)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(srv.Client(), make(chan struct{}), nil).Releases(ctx, dep.Dep{Name: "p", Source: srv.URL + "/empty"}, ""); err == nil {
		t.Error("canceled: want error")
	}
}

// A registry whose listing could not be read fails the dep: its versions are unknown, so a
// mirror that answered must not decide the update on its own. Only a 404/410 or a listing
// without entries falls through to the next registry.
func TestReleasesRegistryUnreadable(t *testing.T) {
	const listing = `<pre><a href="0.9.1/">0.9.1/</a>  03-Sep-2024 15:20    -</pre>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/down/p/":
			http.Error(w, "down", http.StatusServiceUnavailable)
		case "/mirror/p/":
			_, _ = w.Write([]byte(listing))
		case "/empty/p/":
			_, _ = w.Write([]byte(`<html><a href="../">../</a></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	s := New(srv.Client(), nil, nil)
	d := dep.Dep{Name: "p", Source: srv.URL + "/down " + srv.URL + "/mirror", Datasource: Name}
	rels, err := s.Releases(t.Context(), d, "")
	if err == nil || !strings.Contains(err.Error(), "503") || rels != nil {
		t.Fatalf("Releases = %v, %v; want the 503", versions(rels), err)
	}
	if _, err := s.ReleaseTime(t.Context(), d, "0.9.1"); err == nil {
		t.Error("ReleaseTime: want error")
	}

	// A credential in a registry URL stays out of the message.
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("user", "s3cret")
	d = dep.Dep{Name: "p", Source: u.String() + "/missing " + u.String() + "/empty", Datasource: Name}
	if _, err := s.Releases(t.Context(), d, ""); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("empty registries: err = %v", err)
	}
}

func TestAuth(t *testing.T) {
	var gotAuth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		gotAuth = append(gotAuth, user+":"+pass)
		if pass != "helper" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`<a href="0.9.1/">0.9.1/</a>  03-Sep-2024 15:20    -`))
	}))
	defer srv.Close()
	hostPort := strings.TrimPrefix(srv.URL, "http://")
	host, _, _ := strings.Cut(hostPort, ":")
	var helperHost string
	auth := httpx.NewAuth(platform.Info{Host: host}, "tok", func(string) string { return "" },
		httpx.WithHelper(func(_ context.Context, h string) (string, string, bool) {
			helperHost = h
			return "u", "helper", h == hostPort
		}))
	s := New(srv.Client(), nil, auth)
	rels, err := s.Releases(t.Context(), dep.Dep{Name: srv.URL + "/p"}, "")
	if err != nil || len(rels) != 1 {
		t.Fatalf("Releases = %v, %v", rels, err)
	}
	if want := []string{"x-access-token:tok", "u:helper"}; !slices.Equal(gotAuth, want) {
		t.Fatalf("auth = %v, want %v", gotAuth, want)
	}
	// The git credential protocol keys hosts with their port.
	if helperHost != hostPort {
		t.Fatalf("helper host = %q, want %q", helperHost, hostPort)
	}
	// Without helper credentials a 401 is an error.
	gotAuth = nil
	s = New(srv.Client(), nil, httpx.NewAuth(platform.Info{}, "", func(string) string { return "" },
		httpx.WithHelper(func(context.Context, string) (string, string, bool) { return "", "", false })))
	if _, err := s.Releases(t.Context(), dep.Dep{Name: srv.URL + "/p"}, ""); err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("err = %v", err)
	}
}
