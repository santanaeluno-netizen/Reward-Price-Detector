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
func (r *rowReader) vote(ctx context.Context, im Pixels, band expBand) (expReward, error) {
	var seen [3]expReward
	for i, size := range []int{48, 60, 72} {
		text, err := r.read(ctx, im, band, size)
		if err != nil {
			return expReward{Review: true}, err
		}
		v := parseReward(text)
		for _, prev := range seen[:i] {
			if agree(prev, v) {
				return prev, nil
			}
		}
		seen[i] = v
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
		if _, ok := p.Rewards[i.Key]; ok || p.Found[i.Key].Name != "" || i.HasCount || i.Level > 0 || i.Key == "verisium pile" || strings.HasPrefix(i.Key, "support ") {
			return true
		}
	}
	return false
}
func (v expeditionResult) counts(p Prices, now time.Time) (direct, missing, review int) {
	for _, row := range v.rows {
		if row.item.Review {
			review++
		} else if rewardPrice(row.item, p, now).Quoted {
			direct++
		} else {
			missing++
		}
	}
	return
}

// One owner for the WebAssembly interpreter. A new request replaces the
// pending frame. The window thread never waits for Tesseract.
type expRequest struct {
	ctx     context.Context
	id      uint64
	game    uintptr
	bounds  image.Rectangle
	started time.Time
	im      Pixels
	area    expBox
}
type expReply struct {
	id      uint64
	game    uintptr
	bounds  image.Rectangle
	started time.Time
	result  expeditionResult
	err     error
}
type expReader struct{ r *rowReader }

func (e *expReader) reset() {
	if e.r != nil {
		r := e.r
		e.r = nil
		r.close()
	}
}
func (e *expReader) scan(job expRequest) (res expeditionResult, err error) {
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
	if err != nil && job.ctx.Err() == nil {
		e.reset()
	}
	return
}
func runReader(jobs <-chan expRequest, answers chan<- expReply) {
	var reader expReader
	defer reader.reset()
	for job := range jobs {
		result, err := reader.scan(job)
		job.im.Data = nil
		reply := expReply{job.id, job.game, job.bounds, job.started, result, err}
		select {
		case answers <- reply:
		case <-job.ctx.Done():
		}
	}
}
