package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Preserve every distinguishing word. In particular, a missing "Perfect"
// or a damaged level cannot be supplied by nearest-name matching.
func cleanReward(raw string) string {
	s := strings.ToLower(strings.NewReplacer("’", "'", "‘", "'", "×", "x", "(", " ", ")", " ", ":", " ", ";", " ").Replace(raw))
	return strings.Join(strings.Fields(s), " ")
}

var stackPattern = regexp.MustCompile(`^([0-9]{1,5}|[iIlL])\s*[xX×]\s*(.+)$`)
var levelPattern = regexp.MustCompile(`^skill level ([1-9]|1[0-9]|20) (.+)$`)
var gemPattern = regexp.MustCompile(`^(uncut (?:skill|spirit|support) gem|thaumaturgic flux) level ([1-9]|1[0-9]|20)$`)
var bareSkillPattern = regexp.MustCompile(`(?i)^skill\s*:\s*(.+)$`)
var unknownAmount = regexp.MustCompile(`^(?:[0-9]|[[:alpha:]]?[xX×]\s+)`)

type expReward struct {
	Text, Key, Skill, Label string
	Count, Level            int
	HasCount, Review        bool
}

func unlevelledGem(key string) bool {
	switch key {
	case "uncut support gem", "uncut skill gem", "uncut spirit gem":
		return true
	}
	return false
}

func parseReward(text string) expReward {
	text = strings.Join(strings.Fields(text), " ")
	v := expReward{Text: text, Count: 1}
	if len(text) < 3 || len(text) > 100 {
		v.Review = true
		return v
	}
	if m := stackPattern.FindStringSubmatch(text); m != nil {
		q := strings.ToLower(m[1])
		// Only the first character of an explicit multiplier may be an i/l.
		if q == "i" || q == "l" {
			q = "1"
		}
		n, err := strconv.Atoi(q)
		if err != nil || n < 1 || strconv.Itoa(n) != q {
			v.Review = true
			return v
		}
		v.HasCount = true
		v.Count = n
		text = m[2]
	} else if unknownAmount.MatchString(text) {
		v.Review = true
		return v
	}
	key := cleanReward(text)
	v.Key = key
	v.Label = text
	if m := bareSkillPattern.FindStringSubmatch(text); m != nil {
		// Some recipes actually say "Skill: Name". Never infer a level
		// from the zone, the next row, or the presence of a market quote.
		v.Skill = cleanReward(m[1])
		v.Label = m[1]
		v.Review = v.HasCount || len(v.Skill) < 3 || strings.HasPrefix(v.Skill, "level ") || strings.HasPrefix(v.Skill, "uncut ") || strings.ContainsAny(v.Skill, "0123456789")
	} else if m := levelPattern.FindStringSubmatch(key); m != nil {
		v.Level, _ = strconv.Atoi(m[1])
		v.Skill = m[2]
		v.Label = strings.TrimSpace(strings.TrimLeft(strings.Join(strings.Fields(text)[min(3, len(strings.Fields(text))):], " "), ":; "))
		if v.Label == "" || cleanReward(v.Label) != v.Skill {
			v.Label = v.Skill
		}
		v.Label = fmt.Sprintf("%s · N%d", v.Label, v.Level)
		if len(v.Skill) < 3 || strings.HasPrefix(v.Skill, "uncut ") || v.Skill == "thaumaturgic flux" || v.HasCount || strings.ContainsAny(v.Skill, "0123456789") {
			v.Review = true
		}
	} else if unlevelledGem(key) {
		// A standalone reward is valid. An incomplete stack with the
		// parenthesized level cut off is not the same thing.
		v.Review = v.HasCount
	} else if m := gemPattern.FindStringSubmatch(key); m != nil {
		v.Level, _ = strconv.Atoi(m[2])
	} else if strings.HasPrefix(key, "support ") {
		v.Label = strings.TrimSpace(strings.TrimLeft(strings.TrimPrefix(text, strings.Fields(text)[0]), ":; "))
		if cleanReward(v.Label) != strings.TrimPrefix(key, "support ") {
			v.Label = strings.TrimPrefix(key, "support ")
		}
		if v.HasCount || len(v.Label) < 3 {
			v.Review = true
		}
	} else if strings.HasPrefix(key, "skill ") || strings.Contains(key, " level") || strings.HasPrefix(key, "uncut ") || strings.HasPrefix(key, "thaumaturgic flux") {
		v.Review = true
	}
	return v
}

type expPrice struct {
	Title, Total, Detail string
	Quoted, Maximum      bool
}

// The lookup key for a named skill includes the entire name AND its level.
// Ignore bare skill names, levels from other rows, uncut gems and flux.
// Support gems without a level may only use a matching support entry.
func exactReward(v expReward, p Prices) Quote {
	if v.Review || v.Count < 1 || v.Key == "random currency" || v.Key == "verisium pile" || unlevelledGem(v.Key) || (v.Skill != "" && v.Level == 0) {
		return Quote{}
	}
	if v.Skill != "" {
		name := fmt.Sprintf("%s level %d", v.Skill, v.Level)
		q, ok := p.Rewards[name]
		if ok {
			if cleanReward(q.Name) == name && q.Category != "UncutGems" && q.Category != "LineageSupportGems" {
				return q
			}
			return Quote{}
		}
		q = p.Rewards[v.Key]
		if cleanReward(q.Name) == v.Key && q.Category != "UncutGems" && q.Category != "LineageSupportGems" {
			return q
		}
		return Quote{}
	}
	if strings.HasPrefix(v.Key, "support ") {
		name := strings.TrimPrefix(v.Key, "support ")
		q := p.Rewards[name]
		if q.Category == "LineageSupportGems" && cleanReward(q.Name) == name {
			return q
		}
		if q = p.Rewards[v.Key]; cleanReward(q.Name) == v.Key && q.Category != "UncutGems" {
			return q
		}
		return Quote{}
	}
	q, ok := p.Rewards[v.Key]
	if !ok {
		q = p.Found[v.Key]
	}
	if cleanReward(q.Name) != v.Key {
		return Quote{}
	}
	return q
}

// Keep the unrounded market rate through multiplication. A stack and a
// single orb can appear on the same board. Give the unit extra precision
// when multiplying its two-decimal label would change the displayed total.
func exchangePrice(q Quote, digits int) string {
	if !q.Exchange {
		return q.price(false)
	}
	n, unit := q.Ex, " ex"
	if q.Div >= 1 || q.Ex <= 0 {
		n, unit = q.Div, " div"
	}
	if n < .01 || n >= 1000 {
		return q.price(false)
	}
	s := strconv.FormatFloat(n, 'f', digits, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return strings.Replace(s, ".", ",", 1) + unit
}

func rewardPrice(v expReward, p Prices, now time.Time) expPrice {
	if v.Review || v.Count < 1 || v.Key == "" {
		return expPrice{Total: "?", Detail: "Revisar lectura"}
	}
	switch {
	case v.Skill != "" && v.Level == 0, unlevelledGem(v.Key):
		return expPrice{Total: "s/d", Detail: "El juego no indica el nivel"}
	case v.Key == "verisium pile":
		return expPrice{Total: "s/d", Detail: "Cantidad de Verisium desconocida"}
	case v.Key == "random currency":
		return expPrice{Total: "s/d", Detail: fmt.Sprintf("%d monedas aleatorias · sin precio fijo", v.Count)}
	}
	if slot := uniqueSlot(v); slot != "" {
		return uniqueReference(v, slot, p, now)
	}
	q := exactReward(v, p)
	if !q.valid(now) || q.Range {
		if p.Loading && !q.valid(now) {
			return expPrice{Total: "…", Detail: "Cargando precios de poe.ninja"}
		}
		if p.Loaded == 0 && !q.valid(now) {
			return expPrice{Total: "s/d", Detail: "Sin datos de mercado"}
		}
		if v.Skill != "" {
			return expPrice{Total: "s/d", Detail: "Sin precio para esta gema y nivel"}
		}
		if strings.HasPrefix(v.Key, "support ") {
			return expPrice{Total: "s/d", Detail: "Sin cotización de este soporte"}
		}
		return expPrice{Total: "s/d", Detail: "Sin cotización exacta"}
	}
	total := q
	total.Ex *= float64(v.Count)
	total.Div *= float64(v.Count)
	val := expPrice{Total: exchangePrice(total, 2), Quoted: true, Detail: "Por unidad"}
	if v.Count > 1 {
		unit := exchangePrice(q, 2)
		if q.Exchange && (q.Div >= 1 || q.Ex <= 0) == (total.Div >= 1 || total.Ex <= 0) {
			n := q.Ex
			if q.Div >= 1 || q.Ex <= 0 {
				n = q.Div
			}
			rounded, _ := strconv.ParseFloat(strconv.FormatFloat(n, 'f', 2, 64), 64)
			if fmt.Sprintf("%.2f", rounded*float64(v.Count)) != fmt.Sprintf("%.2f", n*float64(v.Count)) {
				unit = exchangePrice(q, 4)
			}
		}
		val.Detail = fmt.Sprintf("%d × %s c/u", v.Count, unit)
	} else if !q.Exchange {
		val.Detail = "Base normal · sin ajustar tiradas"
	}
	return val
}
