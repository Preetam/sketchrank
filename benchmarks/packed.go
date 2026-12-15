package main

import "slices"

// Word layout: prefix sum and [8-bit ratio | 15-bit run length | 9-bit local ID].
type Record struct{ Prefix, Meta uint32 }
type State struct{ first, second, local uint32 }
type Encoder struct {
	n, g int
	buf  []State
	prev []Record
}

func NewEncoder(n, g int) *Encoder {
	if g < 1 || g > 512 || n < 1 {
		panic("bad dimensions")
	}
	b := (n + g - 1) / g
	return &Encoder{n, g, make([]State, b), make([]Record, b)}
}

// Exactly one final value per item per bin, in any order. Absent means zero.
func (e *Encoder) Add(i int, v uint32) {
	if i < 0 || i >= e.n {
		panic("bad id")
	}
	j := i / e.g
	u := &e.buf[j]
	local := uint32(i - j*e.g)
	if v > u.first || v == u.first && local < u.local {
		u.second = u.first
		u.first = v
		u.local = local
	} else if v > u.second {
		u.second = v
	}
}

// Emit one row to caller-owned storage. Never re-reads emitted records.
func (e *Encoder) EndBin(out []Record) {
	for j, u := range e.buf {
		p := e.prev[j]
		var ratio uint32
		if u.second > 0 {
			ratio = uint32((255*uint64(u.second) + uint64(u.first) - 1) / uint64(u.first))
		}
		run := uint32(1)
		if p.Meta&511 == u.local {
			run = min(32767, 1+(p.Meta>>9&32767))
			ratio = max(ratio, p.Meta>>24)
		}
		if p.Prefix > ^uint32(0)-u.first {
			panic("start a new segment before prefix overflow")
		}
		rec := Record{p.Prefix + u.first, ratio<<24 | run<<9 | u.local}
		e.prev[j] = rec
		out[j] = rec
	}
	clear(e.buf)
}

type Packed struct {
	*A
	rows []Record
}

func buildPacked(c C, x []U) *Packed {
	a := setup(c, x, "block")
	a.h = make([]P, 0, c.k)
	z := &Packed{a, make([]Record, a.b*c.t)}
	enc := NewEncoder(c.n, c.g)
	for t := 0; t < c.t; t++ {
		for i := 0; i < c.n; i++ {
			enc.Add(i, x[i*c.t+t])
		}
		enc.EndBin(z.rows[t*a.b : (t+1)*a.b])
	}
	return z
}
func (z *Packed) query(s int) []P {
	a := z.A
	a.h = a.h[:0]
	a.read = 0
	end := (s + a.q) * a.b
	right := z.rows[end-a.b : end]
	var left []Record
	if s > 0 {
		left = z.rows[(s-1)*a.b : s*a.b]
	}
	for j, r := range right {
		if int(r.Meta>>9&32767) < a.q {
			continue
		}
		u := r.Prefix
		if s > 0 {
			u -= left[j].Prefix
		}
		if len(a.h) < a.k || uint64(u) > a.h[0].s {
			a.h = put(a.h, a.k, P{uint64(u), j*a.g + int(r.Meta&511)})
		}
	}
	for j, r := range right {
		u := r.Prefix
		if s > 0 {
			u -= left[j].Prefix
		}
		if len(a.h) == a.k && uint64(u) < a.h[0].s {
			continue
		}
		skip := -1
		if int(r.Meta>>9&32767) >= a.q {
			if len(a.h) == a.k && uint64(u)*uint64(r.Meta>>24) < 255*a.h[0].s {
				continue
			}
			skip = j*a.g + int(r.Meta&511)
		}
		for i := j * a.g; i < min(a.n, (j+1)*a.g); i++ {
			if i != skip {
				a.verify(i, s, 0)
			}
		}
	}
	slices.SortFunc(a.h, cmp)
	return a.h
}
