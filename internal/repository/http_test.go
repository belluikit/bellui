// The HTTP repository tests serve from an in-process httptest server,
// which cannot listen inside a browser.
// (#77's split convention; #79 Phase B.)
//go:build !wasm

package repository

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/storage/repository"

	"github.com/stretchr/testify/assert"
)

// helper function to register the HTTP and HTTPS repositories
func registerRepositories() (*HTTPRepository, *HTTPRepository) {
	http := NewHTTPRepository()
	repository.Register("http", http)
	https := NewHTTPRepository()
	repository.Register("https", https)

	return http, https
}

func TestHTTPRepositoryRegistration(t *testing.T) {
	http, https := registerRepositories()

	// Test HTTPRespository registration for http scheme
	httpurl, err := storage.ParseURI("http://foo.com/bar")
	assert.Nil(t, err)

	httpRepo, err := repository.ForURI(httpurl)
	assert.Nil(t, err)
	assert.Equal(t, http, httpRepo)

	// test HTTPRepository registration for https scheme
	httpsurl, err := storage.ParseURI("https://foo.com/bar")
	assert.Nil(t, err)

	httpsRepo, err := repository.ForURI(httpsurl)
	assert.Nil(t, err)
	assert.Equal(t, https, httpsRepo)
}

func TestHTTPRepositoryBlocksMetadataEndpoint(t *testing.T) {
	registerRepositories()

	// The cloud-metadata / link-local endpoint must never be reachable, even
	// before any network round-trip (pre-rebrand tracker #285).
	u, err := storage.ParseURI("http://169.254.169.254/latest/meta-data/")
	assert.Nil(t, err)

	reader, err := storage.Reader(u)
	assert.NotNil(t, err)
	if reader != nil {
		n, _ := reader.Read(make([]byte, 8))
		assert.Equal(t, 0, n)
	}
}

func TestIsBlockedIP(t *testing.T) {
	blocked := []string{"169.254.169.254", "169.254.0.1", "224.0.0.1", "0.0.0.0", "fe80::1", "ff02::1"}
	for _, s := range blocked {
		assert.True(t, isBlockedIP(net.ParseIP(s)), s)
	}
	// Loopback and private ranges remain reachable for localhost/LAN apps.
	allowed := []string{"127.0.0.1", "10.0.0.1", "192.168.1.5", "8.8.8.8", "::1"}
	for _, s := range allowed {
		assert.False(t, isBlockedIP(net.ParseIP(s)), s)
	}
}

func TestHTTPRepositoryExists(t *testing.T) {
	registerRepositories()

	var validHost string
	invalidPath := "/path-does-not-exist"
	invalidHost := "http://invalid.host.for.test"

	// start a test server to test http calls
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI == invalidPath {
			w.WriteHeader(http.StatusNotFound)
			return
		}
	}))
	defer ts.Close()

	validHost = ts.URL

	// test a valid url
	resExists, err := storage.ParseURI(validHost)
	assert.Nil(t, err)

	exists, err := storage.Exists(resExists)
	assert.Nil(t, err)
	assert.Equal(t, true, exists)

	// test a valid host with an invalid path
	resNotExists, err := storage.ParseURI(validHost + invalidPath)
	assert.Nil(t, err)

	exists, err = storage.Exists(resNotExists)
	assert.Nil(t, err)
	assert.Equal(t, false, exists)

	// test an invalid host
	resInvalid, err := storage.ParseURI(invalidHost + invalidPath)
	assert.Nil(t, err)

	exists, err = storage.Exists(resInvalid)
	assert.NotNil(t, err)
	assert.Equal(t, false, exists)
}

func TestHTTPRepositoryReader(t *testing.T) {
	registerRepositories()

	var validHost string
	invalidPath := "/path-does-not-exist"
	invalidHost := "http://invalid.host.for.test"

	testData := []byte{1, 2, 3, 4, 5}

	// start a test server to test http calls
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI == invalidPath {
			w.WriteHeader(http.StatusNotFound)
		} else {
			w.Write(testData)
		}
	}))
	defer ts.Close()

	validHost = ts.URL

	// test a valid url returning a valid response body
	resExists, err := storage.ParseURI(validHost)
	assert.Nil(t, err)

	data := make([]byte, len(testData))
	// the reader should be obtained without an error
	reader, err := storage.Reader(resExists)
	assert.Nil(t, err)

	// data read from the reader should be equal to testData
	n, err := reader.Read(data)
	assert.Equal(t, err, io.EOF)
	assert.Equal(t, len(data), n)
	assert.Equal(t, testData, data)

	// test a invalid url returning an error
	resInvalid, err := storage.ParseURI(invalidHost)
	assert.Nil(t, err)

	data = make([]byte, len(testData))
	// the reader should not have any data and an error should be obtained
	reader, err = storage.Reader(resInvalid)
	assert.NotNil(t, err)

	// no data should be read from the reader
	n, err = reader.Read(data)
	assert.Nil(t, err)
	assert.Equal(t, 0, n)
}

func TestHTTPRepositoryCanRead(t *testing.T) {
	registerRepositories()

	var validHost string
	invalidPath := "/path-does-not-exist"
	invalidHost := "http://invalid.host.for.test/"

	// start a test server to test http calls
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI == invalidPath {
			w.WriteHeader(http.StatusNotFound)
			return
		}
	}))
	defer ts.Close()

	validHost = ts.URL

	// test a valid url returning a valid response body
	resExists, err := storage.ParseURI(validHost)
	assert.Nil(t, err)

	canRead, err := storage.CanRead(resExists)
	assert.Nil(t, err)
	assert.Equal(t, true, canRead)

	// test a invalid url for a valid host
	resNotExists, err := storage.ParseURI(validHost + invalidPath)
	assert.Nil(t, err)

	canRead, err = storage.CanRead(resNotExists)
	assert.NotNil(t, err)
	assert.Equal(t, false, canRead)

	// test a invalid host
	resInvalid, err := storage.ParseURI(invalidHost)
	assert.Nil(t, err)

	canRead, err = storage.CanRead(resInvalid)
	assert.NotNil(t, err)
	assert.Equal(t, false, canRead)
}

// An http URI with no extension takes its type from the server's
// Content-Type, not from sniffing the body (#1817).
func TestMimeType_UsesContentType(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png; charset=binary")
		io.WriteString(w, "plain looking text")
	}))
	defer srv.Close()
	repository.Register("http", NewHTTPRepository())
	u, err := storage.ParseURI(srv.URL + "/picture")
	if err != nil {
		t.Fatal(err)
	}
	if got := u.MimeType(); got != "image/png" {
		t.Errorf("MimeType = %q, want image/png", got)
	}
}
