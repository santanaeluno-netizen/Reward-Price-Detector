package main

import (
	"context"
	"errors"
	"image"
	"strings"
	"time"
)

type rewardRow struct {
	band expBand
	item expReward
}
type expeditionResult struct {
	panel image.Rectangle
	rows  []rewardRow
}

// Independent resamplings of ONE frame. No edit-distance lookup: a changed
// prefix, amount or level changes the economic meaning of the entire row.
func agree(a, b expReward) bool {
	return !a.Review && !b.Review && a.Key != "" && a.Key == b.Key && a.Count == b.Count && a.Level == b.Level && a.HasCount == b.HasCount
}

// Prices of stacked goods are unsafe if the left edge was cut off.
// Some other reward types legitimately never show a quantity.
func scanLabel(text string) expReward {
	// A single trailing speck can look like punctuation. Names in
	// this panel do not end in a comma or period. Keep inner marks.
	if strings.HasSuffix(text, ",") || strings.HasSuffix(text, ".") {
		text = text[:len(text)-1]
	}
	v := parseReward(text)
	if v.Review || len(v.Key) < 3 || strings.ContainsAny(v.Key, "|@{}[]") || strings.HasSuffix(text, ",") || strings.HasSuffix(text, ".") {
		return expReward{Review: true}
	}
	// A cut just after "Level 2" on a level 20 gem would be a
	// different tradable item. Require the closing delimiter seen in game.
	if v.Level > 0 && v.Skill == "" && (!strings.Contains(text, "(") || !strings.HasSuffix(text, ")")) {
		return expReward{Review: true}
	}
	if v.HasCount || uniqueSlot(v) != "" || v.Skill != "" || unlevelledGem(v.Key) || v.Key == "verisium pile" || strings.HasPrefix(v.Key, "support ") {
		return v
	}
	return expReward{Review: true}
}

func (r *rowReader) vote(ctx context.Context, im Pixels, band expBand) (expReward, error) {
	type pass struct {
		height          int
		smooth, sharpen bool
	}
	// If the first pair disagrees, include one smaller rendering.
	// At large sizes a faint zero can close up, especially in "(Level 20)".
	passes := []pass{
		{40, true, false}, {56, true, false}, {32, true, false}, {42, true, true},
		{56, true, true}, {48, false, false}, {60, false, false}, {72, false, false},
	}
	if band.box.Dy() <= 18 {
		passes = []pass{
			{42, true, true}, {56, true, true}, {34, true, true}, {28, true, true},
			{40, true, false}, {56, true, false}, {48, false, false}, {60, false, false},
		}
	}
	seen := make([]expReward, 0, len(passes))
	for _, pass := range passes {
		text, err := r.read(ctx, im, band, pass.height, pass.smooth, pass.sharpen)
		if err != nil {
			return expReward{Review: true}, err
		}
		v := scanLabel(text)
		if v.Review {
			continue
		}
		for _, prev := range seen {
			if agree(prev, v) {
				return prev, nil
			}
		}
		seen = append(seen, v)
	}
	return expReward{Review: true}, nil
}

var errNoRows = errors.New("Abre Runeshape Combinations o ajusta la lista con Ctrl + Alt + 3 y 4.")

func (r *rowReader) inspect(ctx context.Context, im Pixels, list expList) (expeditionResult, error) {
	out := expeditionResult{panel: list.box}
	for _, band := range list.bands {
		if err := ctx.Err(); err != nil {
			return expeditionResult{}, err
		}
		v, err := r.vote(ctx, im, band)
		if err != nil {
			return expeditionResult{}, err
		}
		out.rows = append(out.rows, rewardRow{band, v})
	}
	if len(out.rows) == 0 {
		return expeditionResult{}, errNoRows
	}
	return out, nil
}
func (v expeditionResult) recognized(p Prices) bool {
	for _, row := range v.rows {
		i := row.item
		if i.Review {
			continue
		}
		if _, ok := p.Rewards[i.Key]; ok || p.Found[i.Key].Name != "" || uniqueSlot(i) != "" || i.HasCount || i.Level > 0 || i.Skill != "" || unlevelledGem(i.Key) || i.Key == "verisium pile" || strings.HasPrefix(i.Key, "support ") {
			return true
		}
	}
	return false
}
func (v expeditionResult) counts(p Prices, now time.Time) (direct, maxima, missing, review int) {
	for _, row := range v.rows {
		if row.item.Review {
			review++
		} else if price := rewardPrice(row.item, p, now); price.Maximum {
			maxima++
		} else if price.Quoted {
			direct++
		} else {
			missing++
		}
	}
	return
}

// One owner for the WebAssembly interpreter. A new request replaces the
// pending frame. The window thread never waits for Tesseract.
type readRequest struct {
	tip     *tipScan
	ctx     context.Context
	id      uint64
	game    uintptr
	bounds  image.Rectangle
	started time.Time
	im      Pixels
	area    expBox
}
type readReply struct {
	card    *tipCard
	grid    Grid
	id      uint64
	game    uintptr
	bounds  image.Rectangle
	started time.Time
	result  expeditionResult
	err     error
}
type localReader struct{ r *rowReader }

func (e *localReader) reset() {
	if e.r != nil {
		r := e.r
		e.r = nil
		r.close()
	}
}
func (e *localReader) scan(job readRequest) (res expeditionResult, err error) {
	defer func() {
		if recover() != nil {
			e.r = nil
			res = expeditionResult{}
			err = errors.New("El lector se reinició. Vuelve a pulsar el atajo de Expedición.")
		}
	}()
	if job.ctx.Err() != nil {
		return res, job.ctx.Err()
	}
	list := job.im.expedition(job.area)
	retried := len(list.bands) == 0
	if retried {
		list = job.im.expeditionFallback(job.area, list)
	}
	if len(list.bands) == 0 {
		return res, errNoRows
	}
	if e.r == nil {
		e.r, err = openReader(job.ctx)
		if err != nil {
			e.r = nil
			return res, err
		}
	}
	res, err = e.r.inspect(job.ctx, job.im, list)
	if !retried && err == nil && !res.recognized(Prices{}) && job.ctx.Err() == nil {
		if other := job.im.expeditionFallback(job.area, list); len(other.bands) > 0 {
			res, err = e.r.inspect(job.ctx, job.im, other)
		}
	}
	if err != nil && job.ctx.Err() == nil {
		e.reset()
	}
	return
}
func (e *localReader) process(job readRequest) (reply readReply) {
	reply = readReply{id: job.id, game: job.game, bounds: job.bounds, started: job.started}
	if job.tip == nil {
		reply.result, reply.err = e.scan(job)
		return
	}
	defer func() {
		if recover() != nil {
			e.r = nil
			reply.err = errNoTip
		}
	}()
	reply.card = &tipCard{}
	reply.grid = job.tip.grid
	if err := job.ctx.Err(); err != nil {
		reply.err = err
		return
	}
	if e.r == nil {
		e.r, reply.err = openReader(job.ctx)
		if reply.err != nil {
			e.r = nil
			return
		}
	}
	var item tipResult
	item, reply.err = e.r.readTitle(job.ctx, job.im, *job.tip)
	if reply.err == nil {
		*reply.card = job.tip.card(item)
	} else if reply.err != errNoTip && job.ctx.Err() == nil {
		e.reset()
	}
	return
}
func runReader(jobs <-chan readRequest, answers chan<- readReply) {
	var reader localReader
	defer reader.reset()
	for job := range jobs {
		reply := reader.process(job)
		job.im.Data = nil
		job.tip = nil
		select {
		case answers <- reply:
		case <-job.ctx.Done():
		}
	}
}
