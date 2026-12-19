package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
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
	body := `{"tag_name":"v95.1.0","draft":false,"prerelease":false,"assets":[{"name":"RewardPriceDetector-Windows-x64.zip","size":5120000,"state":"uploaded"}]}`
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
		{200, body + strings.Repeat(" ", 256*1024), ""},
	} {
		client := &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != releasesAPI || r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Body != nil {
				t.Fatal("unexpected data")
			}
			return response(v.code, v.data), nil
		})}
		if got := checkRelease(context.Background(), client); got != v.want {
			t.Fatalf("got %q want %q", got, v.want)
		}
	}
}
