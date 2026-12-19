package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestNetworkOptIn(t *testing.T) {
	if os.Getenv("RITUAL_NETWORK") == "" {
		t.Skip("Opt-in network test")
	}
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	net := network(t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	ls := net.leagues(ctx)
	fmt.Println("Leagues", ls)
	start := time.Now()
	p := net.load(ctx, defaultLeague)
	fmt.Println("Lookup", p.Loaded, p.Failed, p.Oldest.UTC(), time.Since(start))
	if p.Loaded == 0 {
		_, _, _, err = net.get(ctx, "leagues", "")
		t.Fatal(err)
	}
	if len(p.Found) == 0 {
		t.Fatal("empty market")
	}
	now := time.Now()
	references := 0
	for slot := range slotPage {
		q, _ := p.maxima(slot, now)
		if q.Name == "" {
			t.Errorf("missing market reference for %s", slot)
			continue
		}
		references++
		if slot == "global" {
			references++
		} // Both recipe labels use the global scope.
	}
	t.Logf("Expedition reference labels %d/24", references)
	if _, err := os.Stat(guideImage()); err == nil {
		pic, err := readPicture(guideImage())
		if err != nil {
			t.Fatal(err)
		}
		im := pixels(onCanvas(pic, 1440))
		g, _ := e.locate(im)
		hits := e.detect(im, g)
		checkGuide(t, hits, 1440)
		for _, v := range hits {
			q := p.Found[normName(v.Name)]
			if isOmen(v.Name) && v.Uncertain {
				continue
			}
			if v.Uncertain || !q.valid(time.Now()) {
				t.Error("no comparable", v.Name)
			}
			fmt.Printf("%s | %s | %s | %d | %.3f | uncertain %t\n", v.Name, q.Base, q.price(false), q.Listings, v.Score, v.Uncertain)
		}
	}
	start = time.Now()
	p2 := net.load(ctx, defaultLeague)
	fmt.Println("Cached", p2.Cached, "of", p2.Loaded, time.Since(start))
	if p2.Cached != p.Loaded || p.Loaded != len(types) {
		t.Fail()
	}
}
