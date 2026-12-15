package main

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
	"time"
)

// TA on descending timestamp lists. Stop on strict domination, or switch to
// sequential completion once one quarter of IDs have been visited.
type TA struct {
	*A
	lists      []uint64
	seen       []U
	generation U
}

func (a *TA) appendTimes(first, last int) {
	for t := first; t < last; t++ {
		list := a.lists[t*a.n : (t+1)*a.n]
		for i := range list {
			list[i] = uint64(a.x[i*a.t+t])<<32 | uint64(^U(i))
		}
		slices.Sort(list)
	}
}
func (a *TA) query(s int) []P {
	a.generation++
	a.read = 0
	a.idxRead = 0
	a.h = a.h[:0]
	for j := a.n - 1; j >= 0; j-- {
		threshold := uint64(0)
		for t := s; t < s+a.q; t++ {
			key := a.lists[t*a.n+j]
			a.idxRead++
			threshold += key >> 32
			i := ^U(key)
			if a.seen[i] != a.generation {
				a.seen[i] = a.generation
				a.verify(int(i), s, 0)
			}
		}
		if len(a.h) == a.k && a.h[0].s > threshold {
			break
		}
		if a.read >= a.n*a.q/4 {
			for i, v := range a.seen {
				if v != a.generation {
					a.verify(i, s, 0)
				}
			}
			break
		}
	}
	slices.SortFunc(a.h, cmp)
	return a.h
}
func TestCases(t *testing.T) {
	rng := rand.New(rand.NewSource(66))
	count := 0
	for n := 1; n <= 90; n += 7 {
		for _, g := range []int{1, 4, 29, 120} {
			for _, k := range []int{1, (n + 1) / 2, n} {
				c := C{"edge", "none", n, 13, 1 + rng.Intn(13), k, g, 66}
				x := make([]U, n*13)
				for i := range x {
					if g != 1 {
						x[i] = U(rng.Intn(3))
					}
				}
				s := rng.Intn(14 - c.q)
				_, want := truth(c, x, s)
				for _, name := range []string{"scan", "prefix", "cm2", "block", "hashmax", "sr", "sr2", "sr4", "contig", "stream", "sum1", "nofilter", "nowinner", "ta"} {
					a := setup(c, x, name)
					var got []P
					if name == "ta" {
						a.d = 0
						a.scratch()
						z := TA{a, make([]uint64, n*13), make([]U, n), 0}
						z.appendTimes(0, 13)
						got = z.query(s)
					} else {
						a.init()
						a.ingest(0, 13)
						a.scratch()
						got = a.query(s)
					}
					if !slices.Equal(want, got) {
						t.Fatal(name, c, want, got)
					}
					count++
				}
			}
		}
	}
	t.Log(count, "exact comparisons")
}
func TestSupplement(t *testing.T) {
	if os.Getenv("EXPERIMENT") != "1" {
		t.Skip()
	}
	runtime.LockOSThread()
	runtime.GOMAXPROCS(1)
	debug.SetGCPercent(-1)
	var e error
	build, e = os.Create("results/extra.build.csv")
	must(e)
	defer build.Close()
	fmt.Fprintln(build, "suite,dist,n,t,q,k,g,seed,algo,b,d,index_bytes,scratch_bytes,build_ns,append8_ns")
	file, e := os.Create("results/extra.csv")
	must(e)
	defer file.Close()
	fmt.Fprintln(file, "suite,dist,n,t,q,k,g,seed,algo,mode,trial,start,batch,ns,cpu_ns,raw_reads,index_reads,prune,bucket_prune,lower,upper,top_lower,tau_ratio,tau,resident,major_faults,kth")
	ing, e := os.Create("results/ingestion.csv")
	must(e)
	defer ing.Close()
	fmt.Fprintln(ing, "seed,n,t,algo,round,raw_ns,index_ns")
	// Additional size sweep where broader buckets may reduce sketch work.
	orig := os.Stdout
	os.Stdout = file
	for _, seed := range []int64{17, 101, 619} {
		for _, g := range []int{32, 128, 512, 2048} {
			for _, q := range []int{8, 96} {
				run(C{"tune", "zipf1", 100000, 128, q, 10, g, seed}, 10, false, []string{"scan", "prefix", "block", "sr", "sr2", "hashmax", "contig"})
			}
		}
	}
	os.Stdout = orig
	for _, seed := range []int64{17, 101, 619} {
		for _, dist := range []string{"zipf1", "lognormal", "rotate8", "uniform", "burst", "clustered"} {
			c := C{"ta", dist, 10000, 128, 64, 10, 32, seed}
			x := data(c)
			r := rand.New(rand.NewSource(seed))
			algs := []string{"scan", "prefix", "ta", "sr", "block", "sr2"}
			set := map[string]*A{}
			var z TA
			for _, j := range r.Perm(len(algs)) {
				runtime.GC()
				name := algs[j]
				a := setup(c, x, name)
				set[name] = a
				var mid time.Time
				size, work := 0, 0
				t := time.Now()
				if name == "ta" {
					a.d = 0
					z = TA{a, make([]uint64, len(x)), make([]U, c.n), 0}
					z.appendTimes(0, c.t-8)
					mid = time.Now()
					z.appendTimes(c.t-8, c.t)
					size = 8 * len(x)
					work = 4 * c.n
				} else {
					a.init()
					a.ingest(0, c.t-8)
					mid = time.Now()
					a.ingest(c.t-8, c.t)
					size = a.size()
				}
				end := time.Now()
				a.scratch()
				work += 16*(cap(a.h)+cap(a.queue)+cap(a.low)) + 4*(cap(a.lo)+cap(a.touched)) + 8*len(a.up)
				fmt.Fprintf(build, "ta,%s,%d,%d,%d,%d,%d,%d,%s,%d,%d,%d,%d,%d,%d\n", dist, c.n, c.t, c.q, c.k, c.g, seed, name, a.b, a.d, size, work, end.Sub(t).Nanoseconds(), end.Sub(mid).Nanoseconds())
			}
			runtime.GC()
			for rep := -1; rep < 40; rep++ {
				s := r.Intn(c.t - c.q + 1)
				v, ans := truth(c, x, s)
				for _, j := range r.Perm(len(algs)) {
					name := algs[j]
					a := set[name]
					u, _ := cpu()
					t := time.Now()
					if name == "ta" {
						z.query(s)
					} else {
						a.query(s)
					}
					ns := time.Since(t).Nanoseconds()
					u2, _ := cpu()
					if !slices.Equal(a.h, ans) {
						t2 := fmt.Sprint(name, c, s)
						panic(t2)
					}
					if rep < 0 {
						continue
					}
					l, q, w, y := a.quality(s, v, ans)
					p := 1 - float64(a.read)/float64(c.n*c.q)
					if name == "prefix" {
						p = 0
					}
					bp := -1.
					if a.d > 0 {
						bp = 1 - float64(a.visited)/float64(a.b)
					}
					fmt.Fprintf(file, "ta,%s,%d,%d,%d,%d,%d,%d,%s,ram,%d,%d,1,%d,%d,%d,%d,%f,%f,%f,%f,%f,%f,%d,-1,0,%d\n", dist, c.n, c.t, c.q, c.k, c.g, seed, name, rep, s, ns, u2-u, a.read, a.idxRead, p, bp, l, q, w, y, a.cutoff, ans[c.k-1].s)
				}
			}
		}
		// Timed time-major input -> preallocated item-major raw store -> update one row.
		for _, n := range []int{10000, 100000} {
			c := C{"ingest", "zipf1", n, 128, 64, 10, 32, seed}
			source := data(c)
			row := make([]U, len(source))
			for i, v := range source {
				row[(i%c.t)*n+i/c.t] = v
			}
			names := []string{"scan", "prefix", "sr", "sr2", "sr4", "block", "cm2", "hashmax"}
			rng := rand.New(rand.NewSource(seed))
			for rep := 0; rep < 3; rep++ {
				for _, j := range rng.Perm(len(names)) {
					runtime.GC()
					x := make([]U, len(source))
					a := setup(c, x, names[j])
					a.init()
					var raw, idx int64
					for s := 0; s < c.t; s++ {
						start := time.Now()
						for i, v := range row[s*n : (s+1)*n] {
							x[i*c.t+s] = v
						}
						mid := time.Now()
						a.ingest(s, s+1)
						end := time.Now()
						raw += mid.Sub(start).Nanoseconds()
						idx += end.Sub(mid).Nanoseconds()
					}
					a.scratch()
					_, ans := truth(c, x, 17)
					if !slices.Equal(source, x) || !slices.Equal(ans, a.query(17)) {
						t.Fatal("ingestion")
					}
					fmt.Fprintf(ing, "%d,%d,%d,%s,%d,%d,%d\n", seed, n, c.t, a.name, rep, raw, idx)
				}
			}
		}
	}
	// Ensure records are parseable.
	_, e = file.Seek(0, 0)
	must(e)
	_, e = csv.NewReader(file).ReadAll()
	must(e)
}
