package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func testOmenMarket() CachedPage {
	c := testMarket(Line{ID: "x", PrimaryValue: 3}, Line{ID: "rand", PrimaryValue: 22}, Line{ID: "b", PrimaryValue: .5})
	c.Category = "Ritual"
	c.Page.Items = []ExchangeItem{{"b", "Omen of Amelioration", "Ritual"}, {"x", "Omen of Dextral Exaltation", "Ritual"}, {"rand", "Other", "Ritual"}}
	return c
}
func TestOmenExchange(t *testing.T) {
	c := testOmenMarket()
	p := emptyPrices(defaultLeague)
	p.add(c)
	q := p.Found["omen of amelioration"]
	if !q.Exchange || q.Listings != 0 || q.LowSupply || q.Ex != 105 || q.Div != .5 || len(p.Found) != 2 {
		t.Fatal(p)
	}
	if !strings.Contains(ninja+categoryURL("a b", "Ritual"), "/exchange/current/overview?league=a%20b&type=Ritual") {
		t.Fatal("wrong exchange endpoint")
	}
	if q.valid(stamp.Add(2 * time.Hour)) {
		t.Fatal("expired")
	}
	if results([]Hit{{Name: q.Name, Uncertain: true}}, p, stamp)[0].Short != "?" {
		t.Fatal("unclear Omen was priced")
	}
}
func TestOmenUnknownAndMixedData(t *testing.T) {
	c := testOmenMarket()
	c.Page.Items[1].Category = "Currency"
	c.Page.Items = append(c.Page.Items, ExchangeItem{"b", "Omen of the Hunt", "Ritual"})
	p := emptyPrices(defaultLeague)
	p.add(c)
	if len(p.Found) != 0 || c.Page.usable("Ritual") {
		t.Fatal("accepted conflicting ids")
	}
	bad := testMarket(ex(125))
	bad.Page.Lines[0].Name = "Omen of Amelioration"
	p.add(bad)
	if len(p.Found) > 0 || bad.Page.usable("Ritual") {
		t.Fatal("mixed stash and exchange")
	}
}

func TestBothNinjaIDFormats(t *testing.T) {
	var page Page
	for _, raw := range []string{
		`{"core":{"primary":"divine","rates":{"exalted":248}},"lines":[{"id":729,"name":"Slivertongue","baseType":"Zealot Bow","primaryValue":0.00553,"listingCount":8806}]}`,
		`{"core":{"primary":"divine","rates":{"exalted":276.7}},"lines":[{"id":"om","primaryValue":0.1687,"volumePrimaryValue":970.7}],"items":[{"id":"om","category":"Ritual","name":"Omen of Amelioration"}]}`,
	} {
		page = Page{}
		if err := json.Unmarshal([]byte(raw), &page); err != nil {
			t.Fatal(err)
		}
		p := emptyPrices(defaultLeague)
		if len(page.Items) > 0 {
			if !page.usable("Ritual") {
				t.Fatal("missing exchange line")
			}
			p.add(CachedPage{League: p.League, Category: "Ritual", Page: page, Checked: stamp})
			if q := p.Found["omen of amelioration"]; q.price(false) != "46,7 ex" || q.Listings != 0 {
				t.Fatal(q)
			}
		} else {
			if !page.usable("UniqueWeapons") || page.usable("Ritual") {
				t.Fatal("wrong page")
			}
			p.add(CachedPage{League: p.League, Category: "UniqueWeapons", Page: page, Checked: stamp})
			if q := p.Found["slivertongue"]; q.price(false) != "1,37 ex" || q.Listings != 8806 {
				t.Fatal(q)
			}
		}
	}
}
