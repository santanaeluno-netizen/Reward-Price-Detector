package main

import (
	"context"
	"image"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/draw"
)

func TestUniqueIdentities(t *testing.T) {
	seen := map[string]bool{}
	for _, it := range uniquePool["global"] {
		if it.base == "" || it.key == "" || seen[it.key] || it.slot == "global" || it.slot == "jewellery" || slotPage[it.slot] == 0 {
			t.Fatal("invalid catalog entry", it)
		}
		seen[it.key] = true
	}
	if len(seen) != strings.Count(strings.TrimSpace(uniquePoolTSV), "\n") {
		t.Fatal("skipped or duplicate entries")
	}
	for slot := range slotPage {
		label := "Unique " + slot
		if slot == "global" {
			label = "Rare Unique Item"
		}
		if uniqueSlot(parseReward(label)) != slot || len(uniquePool[slot]) == 0 {
			t.Error(slot)
		}
	}
	for _, s := range []string{"Unique", "Unique Body", "Unique Helmet (f", "Unique Boot", "2x Unique Helmet", "1x Unique Boots", "Unique global", "Unique Item", "Rare Unique", "Skill Level 20: Unique Boots", "Unique Gloves and Boots"} {
		if uniqueSlot(parseReward(s)) != "" {
			t.Errorf("unsafe category %q", s)
		}
	}
	for label, want := range map[string]string{"Unique Body Armor": "body armour", "Unique Jewelry": "jewellery", "Very Rare Unique item": "global"} {
		if uniqueSlot(parseReward(label)) != want {
			t.Error(label)
		}
	}
}

// Synthetic unit fixtures. The program contains no fallback prices.
func gearLine(name, base string, value float64) Line {
	return Line{Name: name, BaseType: base, PrimaryValue: value, ListingCount: 20}
}
func gearPage(category string, lines ...Line) CachedPage {
	c := testMarket(lines...)
	c.Category = category
	return c
}
func TestUniqueMaxima(t *testing.T) {
	p := emptyPrices(defaultLeague)
	helmet := gearLine("The Vertex", "Tribal Mask", 6)
	exotic := helmet
	exotic.Variant = "Special"
	exotic.PrimaryValue = 999
	corrupt := exotic
	corrupt.Variant = ""
	corrupt.Corrupted = true
	unlisted := gearLine("Blood Price", "Fierce Greathelm", 500)
	unlisted.ListingCount = 0
	p.add(gearPage("UniqueArmours", helmet, exotic, corrupt, unlisted,
		gearLine("Alpha's Howl", "Plumed Cap", 4),
		gearLine("The Vertex", "Runemastered Tribal Mask", 80),
		gearLine("Sine Aequo", "Grand Manchettes", 800),
		gearLine("Leopold’s Applause", "Embroidered Gloves", 5),
		gearLine("The Fallen Formation", "Lamellar Mail", 15),
		gearLine("Tabula Rasa", "Garment", 8),
		gearLine("Pragmatism", "Maji Platemail", 120),
		gearLine("Temporalis", "Silk Robe", 4000),
		gearLine("Trampletoe", "Trimmed Greaves", 3),
		gearLine("Seven-League Step", "Featherweight Boots", 7)))
	if q := rewardPrice(parseReward("Rare Unique Item"), p, stamp); q.Maximum || q.Quoted {
		t.Fatal("partial global", q)
	}
	p.add(gearPage("UniqueAccessories", gearLine("Mageblood", "Utility Belt", 100), gearLine("Headhunter", "Heavy Belt", 99)))
	p.add(gearPage("UniqueWeapons", gearLine("Makoto", "Cursed Blade", 13), gearLine("Agnar", "Vampiric Longsword", 10)))
	var v expeditionResult
	for label, want := range map[string][2]string{
		"Unique Helmet": {"The Vertex", "6 div"}, "Unique Gloves": {"Leopold’s Applause", "5 div"}, "Unique Boots": {"Trampletoe", "3 div"}, "Unique Body Armour": {"Tabula Rasa", "8 div"},
		"Unique Jewellery": {"Mageblood", "100 div"}, "Unique Sword": {"Agnar", "10 div"}, "Rare Unique Item": {"Mageblood", "100 div"}, "Very Rare Unique Item": {"Mageblood", "100 div"},
	} {
		item := parseReward(label)
		val := rewardPrice(item, p, stamp)
		if !val.Maximum || val.Quoted || val.Total != want[1] || !strings.Contains(val.Title, want[0]) || strings.Contains(label, "Rare") != strings.Contains(val.Title, "global") {
			t.Error(label, val)
		}
		if label == "Unique Boots" && val.Detail != "Sin confirmar · Seven-League Step (7 div)" {
			t.Error(val)
		}
		if label == "Unique Body Armour" && !strings.Contains(val.Detail, "Sin confirmar · The Fallen Formation") {
			t.Error(val)
		}
		v.rows = append(v.rows, rewardRow{item: item})
	}
	if !v.recognized(emptyPrices(defaultLeague)) {
		t.Fatal("panel of uniques not recognized")
	}
	p.add(testExpPage("Currency", "Orb of Chance", .25))
	v.rows = append(v.rows, rewardRow{item: parseReward("2x Orb of Chance")}, rewardRow{item: parseReward("Unique Sword (f")}, rewardRow{item: parseReward("0x Orb of Chance")})
	if d, m, u, r := v.counts(p, stamp); d != 1 || m != 8 || u != 1 || r != 1 {
		t.Fatal(d, m, u, r)
	}
	if q := rewardPrice(parseReward("The Vertex"), p, stamp); q.Maximum || !q.Quoted || q.Total != "6 div" {
		t.Fatal("direct", q)
	}
}

func TestUniqueMaximaIsolation(t *testing.T) {
	helmet := gearLine("The Vertex", "Tribal Mask", 6)
	for _, mode := range []string{"league", "time", "page", "base", "ambiguous", "loading", "unknown"} {
		p := emptyPrices(defaultLeague)
		c := gearPage("UniqueArmours", helmet)
		switch mode {
		case "league":
			c.League = "Standard"
		case "time":
			c.Checked = stamp.Add(-maxAge)
		case "page":
			c.Category = "UniqueWeapons"
		case "base":
			c.Page.Lines[0].BaseType = "Other"
		case "ambiguous":
			c.Page.Lines = append(c.Page.Lines, helmet)
		case "loading":
			p.Loading = true
			c.Page.Lines = nil
		case "unknown":
			c.Page.Lines[0].Name = "Unknown unique"
		}
		p.add(c)
		result := rewardPrice(parseReward("Unique Helmet"), p, stamp)
		if result.Maximum || result.Quoted || (result.Total == "…") != p.Loading {
			t.Error(mode, result)
		}
	}
}

func TestUniqueRanking(t *testing.T) {
	p := emptyPrices(defaultLeague)
	a, b := gearLine("Alpha's Howl", "Plumed Cap", 6), gearLine("The Vertex", "Tribal Mask", 6)
	b.ListingCount = 97
	p.add(gearPage("UniqueArmours", a, b))
	if first, _ := p.maxima("helmet", stamp); first.Name != b.Name {
		t.Fatal("liquidity tie-break")
	}
	c := gearPage("UniqueArmours", a, b)
	c.Page.Lines[0].PrimaryValue = 9
	c.Page.Lines[0].ListingCount = 1
	c.Page.Core.Primary = "exalted"
	p = emptyPrices(defaultLeague)
	p.add(c)
	q := rewardPrice(parseReward("Unique Helmet"), p, stamp)
	if !q.Maximum || q.Total != "9 ex" || !strings.Contains(q.Detail, "poca oferta") {
		t.Fatal(q)
	}
}

func TestExchangeStackPrecision(t *testing.T) {
	p := emptyPrices(defaultLeague)
	c := testExpPage("Currency", "Orb of Chance", .04109)
	c.Page.Core.Rates["exalted"] = 274
	p.add(c)
	for text, want := range map[string]string{"1x Orb of Chance": "11,26 ex", "2x Orb of Chance": "22,52 ex"} {
		q := rewardPrice(parseReward(text), p, stamp)
		if !q.Quoted || q.Maximum || q.Total != want {
			t.Fatal(text, q)
		}
	}
}

func TestExpeditionPanelBounds(t *testing.T) {
	rect := image.Rect(30, 100, 355, 190)
	if !sameExpeditionPanel(rect, image.Rect(36, 62, 388, 474)) || sameExpeditionPanel(rect, image.Rect(300, 60, 653, 470)) || sameExpeditionPanel(rect, image.Rect(0, 0, 859, 560)) {
		t.Fatal("panel intersection")
	}
	band := func(x, y int) expBand { return expBand{box: image.Rect(x-55, y-7, x, y+7)} }
	prior := expList{rect, []expBand{band(335, 124)}}
	more := expList{rect, []expBand{band(350, 122), band(350, 157)}}
	if !more.extends(prior) || prior.extends(more) {
		t.Fatal("missing rows")
	}
	for _, b := range []expBand{band(350, 140), band(120, 124)} {
		if more.extends(expList{rect, []expBand{b}}) {
			t.Fatal("unrelated panel", b)
		}
	}
}

// Optional private frames. A cropped calibration loses top or bottom rows
// unless the two brightness passes find the same growing parchment.
func TestExpeditionWarmScenes(t *testing.T) {
	for env, labels := range map[string][]string{
		"RPD_ORB_SCREEN":    {"3x Greater Orb of Augmentation", "1x Uncut Spirit Gem (Level 19)", "1x Lesser Jeweller's Orb", "3x Regal Orb", "2x Exalted Orb"},
		"RPD_UNIQUE_SCREEN": {"2x Orb of Chance", "Rare Unique Item", "1x Orb of Chance", "Unique Helmet", "Unique Gloves", "Unique Boots", "Unique Body Armour"},
	} {
		t.Run(env, func(t *testing.T) {
			src := boardFile(t, env)
			base := src.Bounds()
			ctx := context.Background()
			var reader localReader
			defer reader.reset()
			p := emptyPrices(defaultLeague)
			market := os.Getenv("RITUAL_MARKET_DIR")
			if market != "" {
				p = network(market).load(ctx, defaultLeague)
			}
			for _, h := range []int{base.Dy(), 900, 1080, 1440, 2160} {
				pic := src
				if h != base.Dy() {
					dst := image.NewRGBA(image.Rect(0, 0, base.Dx()*h/base.Dy(), h))
					draw.CatmullRom.Scale(dst, dst.Bounds(), src, base, draw.Src, nil)
					pic = dst
				}
				im := pixels(pic)
				for _, box := range []image.Rectangle{{}, image.Rect(30, 167, 344, 387), image.Rect(34, 105, 364, 165)} {
					area, _ := expCorners(box.Min, box.Max, base.Dx(), base.Dy())
					v, err := reader.scan(readRequest{ctx: ctx, im: im, area: area})
					if err != nil || len(v.rows) != len(labels) || !v.recognized(p) {
						t.Errorf("%dp %v got %d rows %v", h, box, len(v.rows), err)
						continue
					}
					for j, row := range v.rows {
						if !agree(parseReward(labels[j]), row.item) {
							t.Errorf("%dp row %d %q expected %q", h, j+1, row.item.Text, labels[j])
						}
					}
					d, m, u, r := v.counts(p, time.Now())
					wantMax := 0
					if env == "RPD_UNIQUE_SCREEN" {
						wantMax = 5
					}
					if r != 0 || market != "" && (d != len(labels)-wantMax || m != wantMax || u != 0) {
						t.Errorf("%dp %v prices %d max %d missing %d review %d", h, box, d, m, u, r)
					}
					t.Logf("%dp %v prices %d max %d missing %d review %d", h, box, d, m, u, r)
				}
			}
		})
	}
}

func TestExpeditionWarmBackdrop(t *testing.T) {
	c := create(1280, 720, 1)
	c.box(0, 0, 1280, 720, 0x594b3e)
	c.box(52, 90, 536, 456, 0xeaddbb)
	for j, s := range []string{"2x Orb of Chance", "Unique Helmet", "Unique Boots", "Unique Gloves", "Unique Body Armour"} {
		c.text(572, 148+j*55, 18, ink, false, s, 445, 'r')
	}
	im := pixels(c.m)
	if len(im.paperPanels(57)) != 0 {
		t.Fatal("fixture no longer reproduces a merged background")
	}
	box, ok := expCorners(image.Pt(52, 190), image.Pt(588, 394), 1280, 720)
	if !ok {
		t.Fatal("bad fixture")
	}
	for _, b := range []expBox{{}, box} {
		if list := im.expedition(b); len(list.bands) != 5 {
			t.Fatalf("%v: %v", b, list)
		}
	}
}

func TestUniqueUnconfirmedIsSeparate(t *testing.T) {
	p := emptyPrices(defaultLeague)
	p.add(gearPage("UniqueArmours", gearLine("Seven-League Step", "Featherweight Boots", 100)))
	q := rewardPrice(parseReward("Unique Boots"), p, stamp)
	if q.Quoted || q.Maximum || q.Total != "s/d" || !strings.Contains(q.Detail, "Sin confirmar") {
		t.Fatal(q)
	}
	p.add(gearPage("UniqueAccessories", gearLine("Mageblood", "Utility Belt", 1000)))
	p.add(gearPage("UniqueWeapons", gearLine("Agnar", "Vampiric Longsword", 10)))
	if q, _ := p.maxima("global", stamp); q.Name != "" {
		t.Fatal("no regular armour prices", q)
	}
	old := gearPage("UniqueArmours", gearLine("Bones of Ullr", "Lattice Sandals", 3))
	old.Checked = stamp.Add(-maxAge)
	p.add(old)
	if q, _ := p.maxima("global", stamp); q.Name != "" {
		t.Fatal("expired armour prices", q)
	}
}
