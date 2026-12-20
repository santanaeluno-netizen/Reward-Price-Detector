package main

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func roundTrip(t *testing.T, s Settings) Settings {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ExileForgeRitual", "ajustes.json")
	if err := putFile(path, s); err != nil {
		t.Fatal(err)
	}
	var restored Settings
	if !getFile(path, &restored) {
		t.Fatal("settings unavailable")
	}
	return fixSettings(restored)
}

func TestLegacyCalibrationAndIndependentResets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ajustes.json")
	legacy := []byte(`{"ExpArea":{"Left":0.02,"Top":0.14,"Right":0.29,"Bottom":0.69},"ExpHot":1,"Hot":2,"League":"Standard","Timer":1,"Grid":{"X":200,"Y":178,"Step":35},"ScreenW":1280,"ScreenH":720}`)
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	var s Settings
	if !getFile(path, &s) {
		t.Fatal("legacy settings")
	}
	s = fixSettings(s)
	if s.ExpAuto || s.GridAuto || s.Grid.Step != 35 || s.ExpArea.Left != .02 || s.League != "Standard" || s.Hot != 2 || s.ExpHot != 1 || s.Timer != 1 {
		t.Fatal(s)
	}
	for i := 0; i < 4; i++ {
		r := roundTrip(t, s)
		if r != s || r.ritualHint(1281, 721) != s.Grid || r.ritualHint(2560, 1440) != (Grid{400, 356, 70}) || r.ritualHint(3440, 1440) != (Grid{}) {
			t.Fatal(r)
		}
	}
	old := s
	s.setRitual(Grid{}, 0, 0, false)
	s = roundTrip(t, s)
	if s.ExpArea != old.ExpArea || s.Grid.Step != 0 {
		t.Fatal("Ritual reset", s)
	}
	s = old
	s.setExpedition(expBox{}, false)
	s = roundTrip(t, s)
	if s.Grid != old.Grid || s.ExpArea != (expBox{}) {
		t.Fatal("Expedition reset", s)
	}
}

func TestLearnOnceInBothOrders(t *testing.T) {
	g := Grid{200, 178, 35}
	v := expeditionResult{panel: image.Rect(32, 109, 362, 385), rows: []rewardRow{{item: scanLabel("2x Exalted Orb")}}}
	for _, ritualFirst := range []bool{false, true} {
		s := fixSettings(Settings{})
		if s.learnRitual(g, 1280, 720, 0) || s.learnExpedition(expeditionResult{panel: v.panel}, 1280, 720) {
			t.Fatal("empty scan saved")
		}
		for _, ritual := range []bool{ritualFirst, !ritualFirst} {
			if ritual {
				if !s.learnRitual(g, 1280, 720, 1) {
					t.Fatal("lost board")
				}
			} else if !s.learnExpedition(v, 1280, 720) {
				t.Fatal("lost list")
			}
			s = roundTrip(t, s)
		}
		old := s
		if !s.GridAuto || !s.ExpAuto || s.learnRitual(Grid{300, 240, 40}, 1600, 900, 3) || s.learnExpedition(v, 2560, 1440) || old != s {
			t.Fatal("auto calibration overwritten", s)
		}
		s.setRitual(Grid{201, 178, 35}, 1280, 720, false)
		s.setExpedition(expBox{.2, .1, .5, .8}, false)
		old = s
		if s.GridAuto || s.ExpAuto || s.learnRitual(g, 1280, 720, 1) || s.learnExpedition(v, 1280, 720) || roundTrip(t, s) != old {
			t.Fatal("manual areas overwritten")
		}
	}
}

func TestTitleAfterSwitchAndRestart(t *testing.T) {
	now := time.Now()
	b := image.Rect(-1280, 0, 0, 720)
	p := image.Pt(300, 200)
	s := roundTrip(t, fixSettings(Settings{Grid: Grid{200, 178, 35}, ScreenW: 1280, ScreenH: 720, ExpArea: expBox{.02, .1, .30, .65}}))
	for _, prev := range []hoverArm{{}, {window: 12, bounds: b, grid: Grid{600, 40, 32}, expires: now.Add(-time.Second)}, {window: 3, bounds: b, grid: Grid{650, 40, 32}, expires: now.Add(time.Second)}} {
		arm := s.armFor(12, b, prev, now)
		if arm.grid != s.Grid || arm.due(12, b, p, now) || !arm.due(12, b, p, now.Add(holdTime)) || arm.due(12, b, p, now.Add(time.Second)) {
			t.Fatal("direct title failed", arm)
		}
	}
	first := Settings{}.armFor(12, b, hoverArm{}, now)
	if first.due(12, b, image.Pt(-1, 24), now) || first.due(12, b, p, now.Add(time.Second)) || !first.due(12, b, p, now.Add(2*time.Second)) {
		t.Fatal("initial title")
	}
}

func TestSwitchWithSavedFrames(t *testing.T) {
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	var reader localReader
	defer reader.reset()
	s := fixSettings(Settings{})
	var saved Settings
	for i, key := range []string{"RITUAL_COLOR", "RPD_ALLOY_SCREEN", "RITUAL_DIM", "RPD_ORB_SCREEN", "RITUAL_COLOR", "RPD_UNIQUE_SCREEN"} {
		im := pixels(boardFile(t, key))
		w, h := im.Width, im.Height
		if i%2 == 0 {
			g := e.ritualGrid(im, s.ritualHint(w, h))
			hits := e.detect(im, g)
			checkAwards(t, hits, key == "RITUAL_DIM")
			if s.learnRitual(g, w, h, len(hits)) != (i == 0) {
				t.Fatal(key)
			}
			t.Log(key, g, len(hits))
		} else {
			area := s.ExpArea
			v, err := reader.scan(readRequest{ctx: context.Background(), im: im, area: area})
			if err != nil || len(v.rows) != map[int]int{1: 9, 3: 5, 5: 7}[i] {
				t.Fatal(key, err, len(v.rows))
			}
			for _, row := range v.rows {
				if row.item.Review {
					t.Error("missed row", key, row)
				}
			}
			if s.learnExpedition(v, w, h) != (i == 1) {
				t.Fatal(key)
			}
			t.Log(key, v.panel, len(v.rows))
		}
		s = roundTrip(t, s)
		if i == 1 {
			saved = s
		}
		if i > 1 && s != saved {
			t.Fatal("alternating changed areas")
		}
	}
	im := pixels(boardFile(t, "RPD_ORB_SCREEN"))
	v, err := reader.scan(readRequest{ctx: context.Background(), im: im, area: expBox{.64, .52, .95, .9}})
	if err != nil || len(v.rows) != 5 || !agree(v.rows[4].item, parseReward("2x Exalted Orb")) {
		t.Fatal(err, v)
	}
}

func TestLowContrastTile(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for i := 0; i < len(img.Pix); i += 4 {
		copy(img.Pix[i:], []byte{6, 7, 12, 255})
	}
	im := pixels(img)
	if im.lit(img.Bounds()) {
		t.Fatal("empty cell")
	}
	for y := 10; y < 28; y++ {
		for x := 12; x < 20; x++ {
			copy(im.Data[img.PixOffset(x, y):], []byte{38, 38, 38, 255})
		}
	}
	if !im.lit(img.Bounds()) {
		t.Fatal("muted icon discarded")
	}
}
