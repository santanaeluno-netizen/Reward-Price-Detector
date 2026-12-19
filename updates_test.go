package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestReleaseNumbers(t *testing.T) {
	if _, ok := parseVersion(version); !ok {
		t.Fatal("invalid embedded version")
	}
	for _, s := range []string{"0.10.0", "1.0.0", "0.9.11"} {
		if !isNewer(s, "0.9.10") {
			t.Error(s)
		}
	}
	for _, s := range []string{"0.9.10", "0.9.8", "0.8.120", "+1.0.0", "1.02.0", "2.3.0-alpha", "9.0", "9.0.0\n", "-1.1.1", "3.0.0/..", ""} {
		if isNewer(s, "0.9.10") {
			t.Error(s)
		}
	}
}
func TestReleaseCheck(t *testing.T) {
	body := `{"tag_name":"v95.1.0","draft":false,"prerelease":false,"assets":[{"name":"RewardPriceDetector-Windows-x64.zip","size":5120000,"state":"uploaded","digest":"sha256:` + strings.Repeat("f", 64) + `","browser_download_url":"` + releaseURL("95.1.0") + `"}]}`
	for _, v := range []struct {
		code       int
		data, want string
	}{
		{200, body, "95.1.0"}, {200, strings.Replace(body, "v95.1.0", "v"+version, 1), ""},
		{200, strings.Replace(body, "draft\":false", "draft\":true", 1), ""},
		{200, strings.Replace(body, "prerelease\":false", "prerelease\":true", 1), ""},
		{200, strings.Replace(body, "uploaded", "new", 1), ""},
		{200, strings.Replace(body, "5120000", "0", 1), ""},
		{200, strings.Replace(body, "95.1.0", "3.8.1-beta", 1), ""},
		{200, strings.Replace(body, ".zip", ".exe", 1), ""}, {404, body, ""}, {403, body, ""}, {200, "{", ""},
		{200, strings.Replace(body, "sha256:", "md5:", 1), ""},
		{200, strings.Replace(body, "github.com/", "untrusted.invalid/", 1), ""},
		{200, strings.Replace(body, "5120000", "999999999", 1), ""},
		{200, strings.Replace(body, "/v95.1.0/", "/v95.0.0/", 1), ""},
		{200, strings.Replace(body, "v95.1.0", "v95.1.0/../", 1), ""},
		{200, body + strings.Repeat(" ", 256*1024), ""},
	} {
		client := &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != releasesAPI || r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Body != nil {
				t.Fatal("unexpected data")
			}
			return response(v.code, v.data), nil
		})}
		got, _ := findRelease(context.Background(), client, version)
		if got.Version != v.want {
			t.Fatalf("got %q want %q", got.Version, v.want)
		}
	}
}

func TestUpdateTransport(t *testing.T) {
	client := releaseClient()
	source, _ := http.NewRequest("GET", releaseURL("1.0.0"), nil)
	for _, base := range []string{"http://release-assets.githubusercontent.com", "https://evil.invalid", "https://release-assets.githubusercontent.com.evil.invalid", "https://github.com", "https://release-assets.githubusercontent.com:88", "https://user@release-assets.githubusercontent.com", "https://release-assets.githubusercontent.com"} {
		target, _ := http.NewRequest("GET", base+"/file.zip", nil)
		ok := client.CheckRedirect(target, []*http.Request{source}) == nil
		if ok != (base == "https://release-assets.githubusercontent.com") {
			t.Fatal(base)
		}
		if client.CheckRedirect(target, []*http.Request{source, target}) == nil {
			t.Fatal("multiple redirects")
		}
	}
	for _, data := range []string{"x", "a garbled archive", "a garbled archive with extra bytes"} {
		client.Transport = fakeTransport(func(req *http.Request) (*http.Response, error) {
			if req.Method != "GET" || req.URL.String() != releaseURL("9.1.0") || req.Header.Get("Authorization") != "" || req.Body != nil {
				t.Fatal(req.URL)
			}
			return response(200, data), nil
		})
		info := releaseInfo{"9.1.0", int64(len("a garbled archive")), sha256.Sum256([]byte("a garbled archive"))}
		if files, err := downloadRelease(context.Background(), client, info, "9.0.0"); !errors.Is(err, errPackage) || files != nil {
			t.Fatal(err)
		}
	}
}

func TestPublicReleaseOptIn(t *testing.T) {
	if os.Getenv("RPD_PUBLIC_TEST") == "" {
		t.Skip("optional GitHub download")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	client := releaseClient()
	// Emulate an old client. Never install or execute a downloaded asset here.
	info, err := findRelease(ctx, client, "0.1.4")
	if err != nil || info.Version == "" {
		t.Fatal(err, info.Version)
	}
	files, err := downloadRelease(ctx, client, info, "0.1.4")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("GitHub v%s, %d bytes, SHA-256 %x, EXE %d bytes\n", info.Version, info.Size, info.Digest, len(files[executableName]))
}
