package updates

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestPinnedPublicKey(t *testing.T) {
	b, _ := pem.Decode(pinned)
	if b == nil || b.Type != "PUBLIC KEY" {
		t.Fatal("missing public key")
	}
	k, err := x509.ParsePKIXPublicKey(b.Bytes)
	if _, ok := k.(ed25519.PublicKey); err != nil || !ok {
		t.Fatal("expected Ed25519")
	}
}
func TestChannel(t *testing.T) {
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	der, _ := x509.MarshalPKIXPublicKey(pub)
	key := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	original := []byte("fixture for update tests")
	a := Artifact{int64(len(original)), fmt.Sprintf("%x", sha256.Sum256(original))}
	m := Manifest{1, "stable", "1.8.4", map[string]string{"de": "Test", "en": "Test"}, map[string]Artifact{"windows": a, "portable": a, "linux": a}}
	body, _ := json.Marshal(m)
	sig := ed25519.Sign(priv, body)
	for _, v := range []string{"1.8.0", "1.8.1", "1.8.2", "1.8.3"} {
		for target, suffix := range suffixes {
			t.Run(v+"-"+target, func(t *testing.T) {
				dir := t.TempDir()
				data := original
				gets := 0
				get := func(_ context.Context, url string) (io.ReadCloser, error) {
					var b []byte
					switch url {
					case catalogRoot + "stable.json":
						b = body
					case catalogRoot + "stable.json.sig":
						b = sig
					case downloadRoot + "1.8.4/TrofeoStudio-1.8.4-" + suffix:
						b = data
						gets++
					default:
						t.Fatal(url)
					}
					return io.NopCloser(bytes.NewReader(b)), nil
				}
				call := func(review string) (Result, error) {
					return run(context.Background(), get, key, v, "stable", target, review, dir)
				}
				r, e := call("")
				if e != nil || !r.Available || gets != 0 {
					t.Fatal(r, e)
				}
				if _, e = call("other"); e == nil || gets != 0 {
					t.Fatal("review mismatch")
				}
				for _, bad := range [][]byte{[]byte("short"), bytes.Repeat([]byte{0}, len(original)), append(bytes.Clone(original), 0)} {
					data = bad
					if _, e = call(r.Review); e == nil {
						t.Fatal("corrupt file")
					}
					if files, _ := os.ReadDir(dir); len(files) != 0 {
						t.Fatal("partial download left behind")
					}
				}
				data = original
				saved, e := call(r.Review)
				if e != nil {
					t.Fatal(e)
				}
				b, e := os.ReadFile(saved.Path)
				if e != nil || !bytes.Equal(b, original) || filepath.Base(saved.Path) != r.File || saved.Digest != m.Files[target].Hash {
					t.Fatal("wrong file")
				}
			})
		}
	}
	for _, v := range []string{"1.8.4", "1.8.5", "1.8.9"} {
		r, _, err := parse(key, body, sig, "stable", v, "linux")
		if err != nil || r.Available {
			t.Fatal(v, err)
		}
	}
	for _, bad := range [][]byte{nil, append(bytes.Clone(body), ' ')} {
		if _, _, err := parse(key, bad, sig, "stable", "1.8.1", "linux"); err == nil {
			t.Fatal("altered catalog")
		}
	}
	if _, _, e := parse(key, body, sig, "preview", "1.8.1", "linux"); e == nil {
		t.Fatal("wrong channel")
	}
	for _, v := range []string{"1.8.4-beta.2", "1.8.4/../x", "1.8.10", "1.9.0", "1.8.3", "1.8.04"} {
		m.Version = v
		b, _ := json.Marshal(m)
		if _, _, e := parse(key, b, ed25519.Sign(priv, b), "stable", "1.8.1", "linux"); e == nil {
			t.Fatal(v)
		}
	}
	m.Channel = "preview"
	m.Version = "1.8.4-beta.10"
	b, _ := json.Marshal(m)
	r, _, e := parse(key, b, ed25519.Sign(priv, b), "preview", "1.8.4-beta.2", "linux")
	if e != nil || !r.Available {
		t.Fatal(e)
	}
}
