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

func TestCorrect(t *testing.T) {
	r := rand.New(rand.NewSource(50))
	total := 0
	for n := 1; n <= 35; n += 2 {
		for _, g := range []int{1, 2, 5, 16, 64} {
			for _, k := range []int{1, (n + 1) / 2, n} {
				c := C{"edge", "", n, 9, 1, k, g, 0}
				x := make([]U, n*9)
				for i := range x {
					if g != 2 {
						x[i] = U(r.Intn(4))
					}
				}
				a := buildPacked(c, x)
				for q := 1; q <= 9; q++ {
					a.q = q
					c.q = q
					for s := 0; s+q <= 9; s++ {
						_, w := truth(c, x, s)
						if !slices.Equal(a.query(s), w) {
							t.Fatal(c, s)
						}
						total++
					}
				}
			}
		}
	}
	t.Log(total, "checks")
}

type method struct {
	name  string
	a     *A
	query func(int) []P
	size  int
	build int64
}

func create(c C, x []U, name string) method {
	t := time.Now()
	if name == "packed" {
		z := buildPacked(c, x)
		return method{name, z.A, z.query, len(z.rows) * 8, time.Since(t).Nanoseconds()}
	}
	if name == "winner" {
		z := buildWinner(c, x)
		return method{name, z.A, z.query, 16 * len(z.cells), time.Since(t).Nanoseconds()}
	}
	a := setup(c, x, name)
	if name == "ta" {
		a.d = 0
		a.scratch()
		z := &TA{a, make([]uint64, len(x)), make([]U, c.n), 0}
		z.appendTimes(0, c.t)
		return method{name, a, z.query, 8 * len(x), time.Since(t).Nanoseconds()}
	}
	a.init()
	a.ingest(0, c.t)
	a.scratch()
	return method{name, a, a.query, a.size(), time.Since(t).Nanoseconds()}
}
func TestBench(t *testing.T) {
	if os.Getenv("BENCH") == "" {
		t.Skip()
	}
	runtime.LockOSThread()
	runtime.GOMAXPROCS(1)
	debug.SetGCPercent(-1)
	f, e := os.Create("timings.csv")
	must(e)
	defer f.Close()
	fmt.Fprintln(f, "dist,n,t,q,k,seed,method,g,index_bytes,build_ns,trial,start,ns,reads")
	for _, seed := range []int64{17, 101, 619, 2027, 7937} {
		for _, dist := range []string{"zipf1", "lognormal", "persistent", "rotate8", "uniform", "clustered", "smd", "seasonal", "sparse90", "large"} {
			c := C{"", dist, 10000, 128, 64, 10, 32, seed}
			if dist == "large" {
				c.dist = "zipf1"
				c.n = 100000
			}
			if dist == "smd" {
				c.n = 1064
				c.t = 512
			}
			x := data(c)
			r := rand.New(rand.NewSource(seed + 77))
			var methods []method
			for _, name := range []string{"scan", "prefix", "sr", "sr2", "block", "ta", "winner", "packed", "hashmax", "cm2"} {
				widths := []int{32}
				if name == "packed" || name == "winner" || name == "block" {
					widths = []int{8, 16, 32, 64, 128, 256, 512}
				}
				if name == "sr" || name == "cm2" || name == "hashmax" {
					widths = []int{32, 64, 128}
				}
				if name == "sr2" {
					widths = []int{128, 512}
				}
				for _, g := range widths {
					c.g = g
					runtime.GC()
					methods = append(methods, create(c, x, name))
				}
			}
			runtime.GC()
			for _, params := range [][2]int{{64, 10}, {8, 10}, {96, 1}, {64, 100}} {
				c.q = params[0]
				c.k = params[1]
				for _, m := range methods {
					a := m.a
					a.q = c.q
					a.k = c.k
					a.h = make([]P, 0, c.k)
					if a.sr() {
						a.low = make([]P, 0, c.k)
						a.touched = make([]U, 0, a.n)
					}
				}
				for rep := -1; rep < 20; rep++ {
					s := r.Intn(c.t - c.q + 1)
					_, ans := truth(c, x, s)
					for _, j := range r.Perm(len(methods)) {
						m := methods[j]
						start := time.Now()
						got := m.query(s)
						ns := time.Since(start).Nanoseconds()
						if !slices.Equal(ans, got) {
							t.Fatal(c, rep, m.name, m.a.g)
						}
						if rep >= 0 {
							fmt.Fprintf(f, "%s,%d,%d,%d,%d,%d,%s,%d,%d,%d,%d,%d,%d,%d\n", c.dist, c.n, c.t, c.q, c.k, seed, m.name, m.a.g, m.size, m.build, rep, s, ns, m.a.read)
						}
					}
				}
			}
		}
	}
}
