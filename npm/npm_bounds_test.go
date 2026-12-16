package npm_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"kdex.dev/crds/npm"
)

// sparseRegistry serves a manifest for @scope/pkg@1.0.0 with no ES module
// markers, so validating it falls back to the tarball, which is tgz.
func sparseRegistry(t *testing.T, tgz []byte) *npm.Registry {
	t.Helper()
	var server *httptest.Server
	server = MockServer(func(mux *http.ServeMux) {
		mux.HandleFunc("/@scope/pkg", func(w http.ResponseWriter, r *http.Request) {
			info := npm.PackageInfo{
				DistTags: npm.DistTags{Latest: "1.0.0"},
				Versions: map[string]npm.PackageJSON{"1.0.0": {
					Name: "@scope/pkg", Version: "1.0.0",
					Dist: npm.PackageDist{Tarball: server.URL + "/tarball/pkg-1.0.0.tgz"},
				}},
			}
			_ = json.NewEncoder(w).Encode(info)
		})
		mux.HandleFunc("/tarball/pkg-1.0.0.tgz", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(tgz)
		})
	})
	t.Cleanup(server.Close)
	return &npm.Registry{Host: strings.Split(server.URL, "://")[1], InSecure: true}
}

const esmPackageJSON = `{"name":"@scope/pkg","version":"1.0.0","type":"module","main":"dist/index.js"}`

// A tarball's package.json is read into memory, so it is bounded; one past
// the bound is refused, not decoded.
func TestRegistry_ValidatePackage_TarballPackageJSONPastTheLimit(t *testing.T) {
	big := `{"name":"@scope/pkg","version":"1.0.0","type":"module","description":"` +
		strings.Repeat("a", npm.MaxTarballPackageJSONBytes) + `"}`
	err := sparseRegistry(t, gzippedTarball(t, []byte(big))).ValidatePackage("@scope/pkg", "1.0.0")
	require.Error(t, err, "a package.json past %d bytes validated", npm.MaxTarballPackageJSONBytes)
	assert.Contains(t, err.Error(), "package.json")
}

// A tarball cut short after a complete package.json value is corrupt, and
// its error must surface: a json Decoder stops at the end of the value, and
// Go 1.27's (json/v2 underneath) drops an error a Read returns with bytes.
func TestRegistry_ValidatePackage_TruncatedTarball(t *testing.T) {
	// Whitespace after the value is valid JSON, so the whole entry decodes;
	// stored (uncompressed) gzip puts the cut inside it.
	entry := []byte(esmPackageJSON + strings.Repeat(" ", 64<<10))
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.NoCompression)
	require.NoError(t, err)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "package/package.json", Mode: 0o644, Size: int64(len(entry))}))
	_, err = tw.Write(entry)
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	whole := buf.Bytes()

	require.NoError(t, sparseRegistry(t, whole).ValidatePackage("@scope/pkg", "1.0.0"),
		"the whole tarball must validate, or the cut proves nothing")

	cut := whole[:512+len(esmPackageJSON)+32<<10]
	err = sparseRegistry(t, cut).ValidatePackage("@scope/pkg", "1.0.0")
	require.Error(t, err, "a tarball cut short after a valid package.json value validated")
	assert.Contains(t, err.Error(), "package.json")
}

// Package metadata is read into memory, so it is bounded; a response past the
// bound is refused.
func TestRegistry_GetPackageInfo_ResponsePastTheLimit(t *testing.T) {
	t.Cleanup(npm.SetMaxPackageInfoBytes(1 << 10))
	server := MockServer(func(mux *http.ServeMux) {
		mux.HandleFunc("/@scope/pkg", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"name":"@scope/pkg","description":"` + strings.Repeat("a", 4<<10) + `"}`))
		})
	})
	defer server.Close()
	registry := &npm.Registry{Host: strings.Split(server.URL, "://")[1], InSecure: true}

	_, err := registry.GetPackageInfo("@scope/pkg")
	require.Error(t, err, "package metadata past the bound was read")
	assert.Contains(t, err.Error(), "@scope/pkg")
}

// A response cut short is an error, not empty package metadata.
func TestRegistry_GetPackageInfo_ResponseCutShort(t *testing.T) {
	server := MockServer(func(mux *http.ServeMux) {
		mux.HandleFunc("/@scope/pkg", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "4096")
			_, _ = w.Write([]byte(`{"name":"@scope/pkg",`))
		})
	})
	defer server.Close()
	registry := &npm.Registry{Host: strings.Split(server.URL, "://")[1], InSecure: true}

	info, err := registry.GetPackageInfo("@scope/pkg")
	assert.Error(t, err, "a response cut short returned %+v", info)
}
