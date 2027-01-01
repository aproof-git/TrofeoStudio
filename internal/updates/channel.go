// Package updates checks signed Pulse catalogs. It never launches installers.
package updates

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:embed public.pem
var pinned []byte

const catalogRoot = "https://raw.githubusercontent.com/aproof-git/TrofeoStudio/update-channel/updates/"
const downloadRoot = "https://github.com/aproof-git/TrofeoStudio/releases/download/v"
const maxPackage = 2 << 30

var versionRE = regexp.MustCompile(`^1\.8\.([0-9])(?:-beta\.([1-9][0-9]{0,3}))?$`)
var checksum = regexp.MustCompile("^[a-f0-9]{64}$")
var suffixes = map[string]string{"windows": "Windows-x64-Setup.exe", "portable": "Windows-x64.zip", "linux": "Linux-x86_64.tar.gz"}

type Artifact struct {
	Size int64  `json:"size"`
	Hash string `json:"sha256"`
}
type Manifest struct {
	Schema  int                 `json:"schema"`
	Channel string              `json:"channel"`
	Version string              `json:"version"`
	Notes   map[string]string   `json:"notes"`
	Files   map[string]Artifact `json:"files"`
}
type Result struct {
	Current, Version, Channel, File, Path, Review string
	Notes                                         map[string]string
	Size                                          int64
	Available                                     bool
	Digest                                        string
}

func rank(v string) int {
	m := versionRE.FindStringSubmatch(v)
	if m == nil {
		return -1
	}
	build := 10000
	if m[2] != "" {
		build, _ = strconv.Atoi(m[2])
	}
	return int(m[1][0]-'0')*10001 + build
}
func parse(key, body, sig []byte, channel, current, target string) (Result, Artifact, error) {
	var empty Result
	var zero Artifact
	block, _ := pem.Decode(key)
	if block == nil {
		return empty, zero, errors.New("key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	k, ok := pub.(ed25519.PublicKey)
	if err != nil || !ok || len(k) != ed25519.PublicKeySize || !ed25519.Verify(k, body, sig) {
		return empty, zero, errors.New("signature")
	}
	var m Manifest
	suffix, known := suffixes[target]
	if json.Unmarshal(body, &m) != nil || m.Schema != 1 || m.Channel != channel || !known ||
		(channel != "stable" && channel != "preview") || rank(current) < 0 || rank(m.Version) < rank("1.8.4-beta.1") ||
		(channel == "stable" && strings.Contains(m.Version, "-")) || len(m.Files) != 3 || strings.TrimSpace(m.Notes["de"]) == "" || strings.TrimSpace(m.Notes["en"]) == "" {
		return empty, zero, errors.New("catalog")
	}
	for name := range suffixes {
		f := m.Files[name]
		if f.Size < 1 || f.Size > maxPackage || !checksum.MatchString(f.Hash) {
			return empty, zero, errors.New("catalog")
		}
	}
	a := m.Files[target]
	return Result{Current: current, Version: m.Version, Channel: channel, File: "TrofeoStudio-" + m.Version + "-" + suffix, Notes: m.Notes, Size: a.Size, Available: rank(m.Version) > rank(current)}, a, nil
}

type fetcher func(context.Context, string) (io.ReadCloser, error)

func fetch(ctx context.Context, url string) (io.ReadCloser, error) {
	c := &http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
		h := r.URL.Hostname()
		if len(via) > 4 || r.URL.Scheme != "https" || r.URL.User != nil || r.URL.Port() != "" || !(h == "github.com" || h == "raw.githubusercontent.com" || h == "release-assets.githubusercontent.com" || h == "objects.githubusercontent.com") {
			return errors.New("redirect")
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, errors.New("network")
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, errors.New("network")
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		if resp.StatusCode == 404 {
			return nil, errors.New("missing")
		}
		return nil, errors.New("network")
	}
	return resp.Body, nil
}
func small(ctx context.Context, get fetcher, url string, n int64) ([]byte, error) {
	r, e := get(ctx, url)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, n+1))
	if e != nil || int64(len(b)) > n {
		return nil, errors.New("catalog")
	}
	return b, nil
}

// An empty expected value means check only. A download must match the exact
// catalog that the user reviewed, even if a new release appears in the meantime.
func Run(ctx context.Context, current, channel, target, expected, dir string) (Result, error) {
	return run(ctx, fetch, pinned, current, channel, target, expected, dir)
}
func run(ctx context.Context, get fetcher, key []byte, current, channel, target, expected, dir string) (Result, error) {
	var zero Result
	if channel != "stable" && channel != "preview" || rank(current) < 0 || suffixes[target] == "" {
		return zero, errors.New("version")
	}
	check, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	url := catalogRoot + channel + ".json"
	body, e := small(check, get, url, 65536)
	if e != nil {
		return zero, e
	}
	sig, e := small(check, get, url+".sig", ed25519.SignatureSize)
	if e != nil {
		return zero, e
	}
	r, a, e := parse(key, body, sig, channel, current, target)
	if e != nil {
		return zero, e
	}
	r.Review = fmt.Sprintf("%x", sha256.Sum256(body))
	if expected == "" {
		return r, nil
	}
	if !r.Available || expected != r.Review || !filepath.IsAbs(dir) {
		return zero, errors.New("changed")
	}
	transfer, stop := context.WithTimeout(ctx, 30*time.Minute)
	defer stop()
	stream, e := get(transfer, downloadRoot+r.Version+"/"+r.File)
	if e != nil {
		return zero, e
	}
	defer stream.Close()
	if os.MkdirAll(dir, 0700) != nil {
		return zero, errors.New("storage")
	}
	dest, e := os.MkdirTemp(dir, "Pulse-")
	if e != nil {
		return zero, errors.New("storage")
	}
	temp := filepath.Join(dest, "package.part")
	f, e := os.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		os.Remove(dest)
		return zero, errors.New("storage")
	}
	defer func() { os.Remove(temp); os.Remove(dest) }()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(stream, a.Size+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil || n != a.Size || hex.EncodeToString(h.Sum(nil)) != a.Hash {
		return zero, errors.New("integrity")
	}
	r.Digest = a.Hash
	r.Path = filepath.Join(dest, r.File)
	if os.Rename(temp, r.Path) != nil {
		return zero, errors.New("storage")
	}
	return r, nil
}
