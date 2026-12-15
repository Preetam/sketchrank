package main

import (
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
	"time"
)

// Replacing each second-place bound by the maximum is always safe.
// Both arms run identical machine code. Only the stored bound differs.
// Packed uses 255/255 for the disabled bound. Both arms retain winner IDs
// and run information and use the same bucket size and membership.
func TestAblation(t *testing.T) {
	if os.Getenv("ABLATE") != "1" {
		t.Skip("run with ABLATE=1")
	}
	runtime.LockOSThread()
	runtime.GOMAXPROCS(1)
	debug.SetGCPercent(-1)
	f, e := os.Create("ablation.csv")
	must(e)
	defer f.Close()
	fmt.Fprintln(f, "dist,n,t,q,k,g,seed,trial,start,method,enabled,ns,raw_reads")
	for _, seed := range []int64{71, 199, 313, 421, 557} {
		for _, name := range []string{"zipf1", "persistent", "rotate8", "uniform", "lognormal", "sparse90", "smd", "large"} {
			c := C{"matched", name, 10000, 128, 64, 10, 64, seed}
			if name == "smd" {
				c.n = 1064
				c.t = 512
				c.g = 16
			}
			if name == "large" {
				c.dist = "zipf1"
				c.n = 100000
				c.g = 512
			}
			rng := rand.New(rand.NewSource(1800 + seed))
			runtime.GC()
			x := data(c)
			type arm struct {
				name    string
				a       *A
				query   func(int) []P
				enabled int
			}
			methods := make([]arm, 0, 4)
			for _, v := range rng.Perm(4) {
				var m arm
				if v < 2 {
					a := buildWinner(c, x)
					if v == 0 {
						for j := range a.cells {
							a.cells[j].second = a.cells[j].first
						}
					}
					m = arm{"winner", a.A, a.query, 0}
				} else {
					a := buildPacked(c, x)
					if v == 2 {
						for j := range a.rows {
							a.rows[j].Meta |= 0xff000000
						}
					}
					m = arm{"packed", a.A, a.query, 0}
				}
				m.enabled = v % 2
				methods = append(methods, m)
			}
			runtime.GC()
			for rep := -2; rep < 40; rep++ {
				s := rng.Intn(c.t - c.q + 1)
				_, want := truth(c, x, s)
				for _, j := range rng.Perm(4) {
					m := methods[j]
					start := time.Now()
					got := m.query(s)
					ns := time.Since(start).Nanoseconds()
					if !slices.Equal(want, got) {
						t.Fatal(c, rep, m.name, m.enabled)
					}
					if rep >= 0 {
						fmt.Fprintf(f, "%s,%d,%d,%d,%d,%d,%d,%d,%d,%s,%d,%d,%d\n", c.dist, c.n, c.t, c.q, c.k, c.g, seed, rep, s, m.name, m.enabled, ns, m.a.read)
					}
				}
			}
		}
	}
}
