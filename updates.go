package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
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

const executableName = "RewardPriceDetector.exe"
const maxPackage = 48 << 20

type releaseInfo struct {
	Version string
	Size    int64
	Digest  [sha256.Size]byte
}

var errRelease = errors.New("no se pudo comprobar la publicación de GitHub")
var errPackage = errors.New("el paquete de actualización no superó la verificación")

func releaseClient() *http.Client {
	return &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		u := req.URL
		// The API is never allowed to redirect. A pinned release URL may
		// redirect directly to GitHub's release CDN and nowhere else.
		if len(via) != 1 || via[0].URL.Host != "github.com" || u.Scheme != "https" || u.Host != "release-assets.githubusercontent.com" || u.User != nil {
			return http.ErrUseLastResponse
		}
		return nil
	}}
}

func releaseURL(tag string) string {
	return "https://github.com/" + repository + "/releases/download/v" + tag + "/" + windowsAsset
}

func findRelease(ctx context.Context, client *http.Client, current string) (releaseInfo, error) {
	var none releaseInfo
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesAPI, nil)
	if err != nil {
		return none, errRelease
	}
	req.Header.Set("User-Agent", "RewardPriceDetector/"+version)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := client.Do(req)
	if err != nil {
		return none, errRelease
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return none, errRelease
	}
	var data struct {
		Tag               string `json:"tag_name"`
		Draft, Prerelease bool
		Assets            []struct {
			Name, State, Digest string
			Size                int64
			Link                string `json:"browser_download_url"`
		}
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 256*1024+1))
	if err != nil || len(raw) > 256*1024 || json.Unmarshal(raw, &data) != nil || data.Draft || data.Prerelease {
		return none, errRelease
	}
	tag, hasV := strings.CutPrefix(data.Tag, "v")
	if _, ok := parseVersion(tag); !hasV || !ok {
		return none, errRelease
	}
	if !isNewer(tag, current) {
		return none, nil
	}
	var info releaseInfo
	for _, a := range data.Assets {
		if a.Name != windowsAsset {
			continue
		}
		digest, ok := strings.CutPrefix(a.Digest, "sha256:")
		sum, err := hex.DecodeString(digest)
		if info.Version != "" || a.State != "uploaded" || a.Size <= 0 || a.Size > maxPackage || a.Link != releaseURL(tag) || !ok || err != nil || len(sum) != sha256.Size {
			return none, errRelease
		}
		info.Version, info.Size = tag, a.Size
		copy(info.Digest[:], sum)
	}
	if info.Version == "" {
		return none, errRelease
	}
	return info, nil
}

func downloadRelease(ctx context.Context, client *http.Client, info releaseInfo, current string) (verifiedFiles, error) {
	if !isNewer(info.Version, current) || info.Size <= 0 || info.Size > maxPackage {
		return nil, errPackage
	}
	// Build the URL locally. Never follow a URL or asset path supplied by the ZIP.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseURL(info.Version), nil)
	if err != nil {
		return nil, errPackage
	}
	req.Header.Set("User-Agent", "RewardPriceDetector/"+version)
	req.Header.Set("Accept", "application/octet-stream")
	req.Header.Set("Accept-Encoding", "identity")
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("no se pudo descargar la actualización")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || res.ContentLength > 0 && res.ContentLength != info.Size {
		return nil, errPackage
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, info.Size+1))
	if err != nil {
		return nil, errPackage
	}
	return inspectPackage(info, b)
}
