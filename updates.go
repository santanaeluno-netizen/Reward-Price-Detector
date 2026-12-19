package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

//go:embed VERSION
var embeddedVersion string
var version = strings.TrimSpace(embeddedVersion)

const projectName = "Reward Price Detector"
const credit = "by Exile Forge"
const author = "Santana"
const repository = "santanaeluno-netizen/Reward-Price-Detector"
const releasesPage = "https://github.com/" + repository + "/releases/latest"
const releasesAPI = "https://api.github.com/repos/" + repository + "/releases/latest"
const windowsAsset = "RewardPriceDetector-Windows-x64.zip"

func parseVersion(tag string) ([3]int, bool) {
	var v [3]int
	parts := strings.Split(tag, ".")
	if len(parts) != 3 {
		return v, false
	}
	for i, s := range parts {
		if len(s) < 1 || len(s) > 6 {
			return v, false
		}
		a, err := strconv.Atoi(s)
		if err != nil || a < 0 || strconv.Itoa(a) != s {
			return v, false
		}
		v[i] = a
	}
	return v, true
}
func isNewer(tag, base string) bool {
	a, ok := parseVersion(tag)
	b, valid := parseVersion(base)
	if !ok || !valid {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// Only a version number is consumed. A click opens a fixed page, never
// an address taken from a response. No executable is fetched or launched.
func checkRelease(ctx context.Context, client *http.Client) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesAPI, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "RewardPriceDetector/"+version)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return ""
	}
	var data struct {
		Tag               string `json:"tag_name"`
		Draft, Prerelease bool
		Assets            []struct {
			Name, State string
			Size        int64
		}
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 256*1024+1))
	if err != nil || len(raw) > 256*1024 || json.Unmarshal(raw, &data) != nil || data.Draft || data.Prerelease {
		return ""
	}
	tag, ok := strings.CutPrefix(data.Tag, "v")
	if !ok || !isNewer(tag, version) {
		return ""
	}
	for _, a := range data.Assets {
		if a.Name == windowsAsset && a.Size > 0 && a.State == "uploaded" {
			return tag
		}
	}
	return ""
}
func latestVersion() string {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return checkRelease(ctx, client)
}
