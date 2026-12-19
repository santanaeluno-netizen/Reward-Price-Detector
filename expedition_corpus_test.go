package main

import (
	"context"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Optional independent, labelled panel crops. No downloaded files or
// screenshots are bundled. See docs/auditoria-expedicion-0.3.3.md.
func TestExpeditionPublicPanels(t *testing.T) {
	dir := os.Getenv("RPD_EXPEDITION_CORPUS")
	if dir == "" {
		t.Skip("set RPD_EXPEDITION_CORPUS to tests/data/en from RuneHelper")
	}
	paths, err := filepath.Glob(filepath.Join(dir, "panels", "*", "*.png"))
	if err != nil || len(paths) != 28 {
		t.Fatalf("need the pinned set of 28 panels, got %d (%v)", len(paths), err)
	}
	ctx := context.Background()
	var scanner localReader
	defer scanner.reset()
	prices := emptyPrices(defaultLeague)
	if market := os.Getenv("RITUAL_MARKET_DIR"); market != "" {
		prices = network(market).load(ctx, defaultLeague)
	}
	annotation := regexp.MustCompile(`^qty=([0-9]+) name="(.+)"$`)
	unstacked := regexp.MustCompile(`^(?:Skill[: ]|Support:|(?:Very Rare |Rare )?Unique )`)
	total, correct, direct, maxima, unpriced := 0, 0, 0, 0, 0
	for _, path := range paths {
		id := filepath.Join(filepath.Base(filepath.Dir(path)), filepath.Base(path))
		truth, err := os.ReadFile(filepath.Join(dir, "truth", id+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(truth), "\r", "")), "\n")
		if len(lines) < 2 || lines[0] != fmt.Sprintf("rows=%d", len(lines)-1) {
			t.Fatal("bad labels", id)
		}
		// Use the supplied crop at native resolution, with no rescaling,
		// added margin, row coordinates or price hints.
		imData, err := readPicture(path)
		if err != nil {
			t.Fatal(err)
		}
		im := pixels(imData)
		area, ok := expCorners(image.Point{}, image.Pt(im.Width, im.Height), im.Width, im.Height)
		if !ok {
			t.Fatal(id, "invalid area")
		}
		result, err := scanner.scan(readRequest{ctx: ctx, im: im, area: area})
		total += len(lines) - 1
		if err != nil || len(result.rows) != len(lines)-1 {
			t.Errorf("%s: %d rows, want %d (%v)", id, len(result.rows), len(lines)-1, err)
			continue
		}
		for i, row := range result.rows {
			m := annotation.FindStringSubmatch(lines[i+1])
			if m == nil {
				t.Fatal(id, lines[i+1])
			}
			amount, _ := strconv.Atoi(m[1])
			item := row.item
			wantCount := !unstacked.MatchString(m[2])
			if item.Review || item.Key != cleanReward(m[2]) || item.Count != amount || item.HasCount != wantCount {
				t.Errorf("%s row %d: %q, want %s", id, i+1, item.Text, lines[i+1])
				continue
			}
			correct++
			q := rewardPrice(item, prices, time.Now())
			switch {
			case q.Maximum:
				maxima++
			case q.Quoted:
				direct++
			default:
				unpriced++
			}
		}
	}
	t.Logf("%d/%d rows in order, %d pages, %d exact prices, %d maxima, %d without price", correct, total, prices.Loaded, direct, maxima, unpriced)
	if total != 256 || correct != total {
		t.Fail()
	}
}
