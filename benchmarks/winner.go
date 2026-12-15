package main

import "slices"

// Contiguous buckets. Two prefix sums, plus a certificate of the current
// winner's uninterrupted run. The second score includes tied maxima.
type cell struct{ first, second, id, since U }
type Winners struct {
	*A
	cells []cell
}

func buildWinner(c C, x []U) *Winners {
	a := setup(c, x, "block")
	z := &Winners{a, make([]cell, (c.t+1)*a.b)}
	a.h = make([]P, 0, c.k)
	for t := 0; t < c.t; t++ {
		for j := 0; j < a.b; j++ {
			begin := j * c.g
			var high, next U
			id := U(begin)
			for i := begin; i < min(c.n, begin+c.g); i++ {
				v := x[i*c.t+t]
				if v > high {
					next = high
					high = v
					id = U(i)
				} else if v > next {
					next = v
				}
			}
			p := z.cells[t*a.b+j]
			start := U(t)
			if id == p.id {
				start = p.since
			}
			z.cells[(t+1)*a.b+j] = cell{p.first + high, p.second + next, id, start}
		}
	}
	return z
}
func (z *Winners) query(s int) []P {
	a := z.A
	a.read = 0
	a.h = a.h[:0]
	left := z.cells[s*a.b : (s+1)*a.b]
	right := z.cells[(s+a.q)*a.b : (s+a.q+1)*a.b]
	// Score each certified winner once. If evicted it can never re-enter.
	for j, r := range right {
		if r.since <= U(s) {
			v := uint64(r.first - left[j].first)
			if len(a.h) < a.k || v > a.h[0].s {
				a.h = put(a.h, a.k, P{v, int(r.id)})
			}
		}
	}
	for j, r := range right {
		bound := r.first - left[j].first
		skip := -1
		if r.since <= U(s) {
			bound = r.second - left[j].second
			skip = int(r.id)
		}
		if len(a.h) == a.k && uint64(bound) < a.h[0].s {
			continue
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
