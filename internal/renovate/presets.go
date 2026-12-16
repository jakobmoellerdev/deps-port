package renovate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/open-component-model/deps/internal/httpx"
)

// Renovate's built-in presets (config:recommended, :automergeMinor, schedule:weekly, …) are
// Renovate's code, licensed AGPL-3.0-only. deps does not compile them in: they are kept as data
// in PresetsFile (see third_party/renovate/README.md), shipped as a separate file next to the
// binary in the release archives and packages, and read at run time through Presets the first
// time a configuration extends one.

// PresetsFile is the repository path of the Renovate built-in presets deps translates.
const PresetsFile = "third_party/renovate/presets.json"

// PresetsEnv names a local copy or URL of PresetsFile to read instead of the default.
const PresetsEnv = "DEPS_RENOVATE_PRESETS"

// PresetsURL returns the URL of PresetsFile in deps' repository at ref (a tag or commit).
func PresetsURL(ref string) string {
	return "https://raw.githubusercontent.com/open-component-model/deps/" + ref + "/" + PresetsFile
}

// maxPresetsSize bounds the built-in presets file.
const maxPresetsSize = 4 << 20

// Presets reads the built-in presets file from Source once; a nil *Presets has none.
type Presets struct {
	Source string       // a local file, or an http(s) URL
	Client *http.Client // fetches a URL Source; nil = http.DefaultClient
	// SHA256 is the hex digest the file must have ("" = any): PresetsSHA256 ties a shipped or
	// downloaded file to the PresetsFile this binary was built with.
	SHA256 string

	once sync.Once
	m    map[string]any
	err  error
}

// get returns a copy of built-in preset name ("<group>:<name>"); ok is false when the file has
// no such preset.
func (p *Presets) get(ctx context.Context, name string) (frag map[string]any, ok bool, err error) {
	if p == nil {
		return nil, false, errors.New("not available here")
	}
	p.once.Do(func() { p.m, p.err = p.load(ctx) })
	if p.err != nil {
		return nil, false, fmt.Errorf("reading %s: %w (set %s to a copy of deps' %s)", p.Source, p.err, PresetsEnv, PresetsFile)
	}
	v, ok := p.m[name].(map[string]any)
	if !ok {
		return nil, false, nil
	}
	return cloneJSON(v).(map[string]any), true, nil // callers mutate the fragment (setOrigins)
}

func (p *Presets) load(ctx context.Context) (map[string]any, error) {
	src, err := p.read(ctx)
	if err != nil {
		return nil, err
	}
	if p.SHA256 != "" {
		if sum := sha256.Sum256(src); hex.EncodeToString(sum[:]) != p.SHA256 {
			return nil, fmt.Errorf("sha256 %x, want %s: not the file this deps was built with", sum, p.SHA256)
		}
	}
	v, err := parseJSON5(src)
	if err != nil {
		return nil, err
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("not an object")
	}
	return m, nil
}

func (p *Presets) read(ctx context.Context) ([]byte, error) {
	if !strings.HasPrefix(p.Source, "https://") && !strings.HasPrefix(p.Source, "http://") {
		return os.ReadFile(p.Source)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.Source, http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", httpx.UserAgent())
	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxPresetsSize+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxPresetsSize {
		return nil, fmt.Errorf("larger than %d bytes", maxPresetsSize)
	}
	return b, nil
}
