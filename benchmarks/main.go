package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"syscall"
	"time"
	"unsafe"
)

type U = uint32
type C struct {
	label, dist   string
	n, t, q, k, g int
	seed          int64
}

func hash(a uint64) uint64 {
	a += 0x9e3779b97f4a7c15
	a = (a ^ (a >> 30)) * 0xbf58476d1ce4e5b9
	a = (a ^ (a >> 27)) * 0x94d049bb133111eb
	return a ^ (a >> 31)
}
func data(c C) []U {
	x := make([]U, c.n*c.t)
	if c.dist == "smd" {
		f, e := os.Open("smd.bin")
		must(e)
		defer f.Close()
		must(binary.Read(f, binary.LittleEndian, x))
		return x
	}
	r := rand.New(rand.NewSource(c.seed))
	ranks := r.Perm(c.n)
	for i, p := range ranks {
		rate := func(alpha float64) float64 { return 900000 / math.Pow(float64(p+1), alpha) }
		base := rate(1)
		switch c.dist {
		case "zipf06":
			base = rate(.6)
		case "zipf14":
			base = rate(1.4)
		case "lognormal":
			base = math.Min(800000, 3000*math.Exp(1.4*r.NormFloat64()))
		}
		phase := r.Intn(32)
		for t := 0; t < c.t; t++ {
			z := r.Float64()
			v := base * (.8 + .2*z)
			switch c.dist {
			case "uniform":
				v = 10000 * z
			case "noise":
				v = math.Min(1e6, 1000*math.Exp(r.NormFloat64()*1.5))
			case "seasonal":
				v *= 1 + .8*math.Sin(float64(t+phase)*math.Pi/16)
			case "burst":
				if r.Intn(300) == 0 {
					v = 800000
				}
			case "sparse90", "sparse99":
				if (c.dist == "sparse90" && r.Intn(10) != 0) || (c.dist == "sparse99" && r.Intn(100) != 0) {
					v = 0
				}
			case "rotate1", "rotate8", "rotate32", "persistent":
				d := map[string]int{"rotate1": 1, "rotate8": 8, "rotate32": 32, "persistent": c.t}[c.dist]
				v = 100 * z
				if (p+37*(t/d))%c.n < 32 {
					v += 800000
				}
			case "adversary":
				v = 1000 // all tied
			case "striped":
				v = 5
				if i%c.g == t%c.g {
					v = 800000
				}
			case "clustered":
				v = 900000 * (.8 + .2*z) / float64(i+1)
			}
			x[i*c.t+t] = U(v + .5)
		}
	}
	return x
}
func must(e error) {
	if e != nil {
		panic(e)
	}
}

type P struct {
	s uint64
	i int
}

func better(a, b P) bool { return a.s > b.s || a.s == b.s && a.i < b.i }

// Worst-first for top k, best-first for work queues.
func down(h []P, i int, best bool) {
	v := h[i]
	for j := i*2 + 1; j < len(h); j = i*2 + 1 {
		if j+1 < len(h) && better(h[j+1], h[j]) == best {
			j++
		}
		if better(h[j], v) != best {
			break
		}
		h[i] = h[j]
		i = j
	}
	h[i] = v
}
func put(h []P, k int, v P) []P {
	if len(h) < k {
		j := len(h)
		h = append(h, v)
		for j > 0 {
			p := (j - 1) / 2
			if !better(h[p], v) {
				break
			}
			h[j] = h[p]
			j = p
		}
		h[j] = v
	} else if better(v, h[0]) {
		h[0] = v
		down(h, 0, false)
	}
	return h
}
func sum(a []U) uint64 {
	var x, y, z, w U
	for len(a) >= 4 {
		x += a[0]
		y += a[1]
		z += a[2]
		w += a[3]
		a = a[4:]
	}
	for _, v := range a {
		x += v
	}
	return uint64(x + y + z + w)
}

type table struct {
	off, ids, which, m, w []U
	cm                    []uint64
}
type A struct {
	C
	name                   string
	b, d                   int
	x, pref                []U
	tabs                   []table
	h, low, queue          []P
	lo, touched            []U
	up                     []uint64
	read, visited, idxRead int
	cutoff                 uint64
}

func (a *A) size() int {
	n := len(a.pref) * 4
	for _, f := range a.tabs {
		n += 4*(len(f.off)+len(f.ids)+len(f.which)+len(f.m)+len(f.w)) + 8*len(f.cm)
	}
	return n
}
func (a *A) sr() bool {
	return a.name == "nofilter" || a.name == "nowinner" || a.name == "sr" || a.name == "sr2" || a.name == "sr4" || a.name == "contig"
}
func (a *A) contiguous() bool { return a.name == "stream" || a.name == "block" || a.name == "contig" }
func (a *A) init() {
	n, t, b := a.n, a.t, a.b
	switch a.name {
	case "scan":
		return
	case "prefix":
		a.pref = make([]U, n*(t+1))
		return
	}
	a.tabs = make([]table, a.d)
	for l := range a.tabs {
		f := &a.tabs[l]
		if !a.contiguous() {
			f.off = make([]U, b+1)
			f.ids = make([]U, n)
			f.which = make([]U, n)
			key := hash(uint64(a.seed) + uint64(l)*97459)
			for i := 0; i < n; i++ {
				j := hash(uint64(i)^key) % uint64(b)
				f.which[i] = U(j)
				f.off[j+1]++
			}
			for j := 0; j < b; j++ {
				f.off[j+1] += f.off[j]
			}
			pos := slices.Clone(f.off)
			for i, j := range f.which {
				f.ids[pos[j]] = U(i)
				pos[j]++
			}
		}
		if a.name == "sum1" || a.name == "cm2" {
			f.cm = make([]uint64, b*(t+1))
		} else if a.sr() {
			f.m = make([]U, b*t)
			f.w = make([]U, b*t)
		} else {
			f.m = make([]U, b*(t+1))
		}
	}
}
func (a *A) ingest(start, end int) {
	n, t, b := a.n, a.t, a.b
	if a.name == "scan" {
		return
	}
	if a.name == "prefix" {
		for s := start; s < end; s++ {
			prev := a.pref[s*n : (s+1)*n]
			cur := a.pref[(s+1)*n : (s+2)*n]
			for i, v := range prev {
				cur[i] = v + a.x[i*t+s]
			}
		}
		return
	}
	cont, sr := a.contiguous(), a.sr()
	for _, f := range a.tabs {
		for s := start; s < end; s++ {
			if f.cm != nil {
				cur := f.cm[(s+1)*b : (s+2)*b]
				copy(cur, f.cm[s*b:(s+1)*b])
				for i, j := range f.which {
					cur[j] += uint64(a.x[i*t+s])
				}
				continue
			}
			base := (s + 1) * b
			if sr {
				base = s * b
			}
			m := f.m[base : base+b]
			var w []U
			if sr {
				w = f.w[base : base+b]
			}
			if cont {
				for j := range m {
					v := U(0)
					id := j * a.g
					for i := id; i < min(n, (j+1)*a.g); i++ {
						u := a.x[i*t+s]
						if u > v {
							v = u
							id = i
						}
					}
					m[j] = v
					if sr {
						w[j] = U(id)
					}
				}
			} else {
				for i, j := range f.which {
					u := a.x[i*t+s]
					if u > m[j] {
						m[j] = u
						if sr {
							w[j] = U(i)
						}
					}
				}
			}
			if !sr {
				for j := range m {
					m[j] += f.m[s*b+j]
				}
			}
		}
	}
}
func (a *A) scratch() {
	a.h = make([]P, 0, a.k)
	if a.sr() {
		a.lo = make([]U, a.n)
		a.touched = make([]U, 0, min(a.n, a.q*a.b))
		a.low = make([]P, 0, a.k)
	}
	if a.d > 0 {
		a.up = make([]uint64, a.b*a.d)
		if !a.sr() {
			a.queue = make([]P, 0, a.b)
		}
	}
}
func (a *A) bounds(s int) {
	a.cutoff = 0
	b := a.b
	for l, f := range a.tabs {
		u := a.up[l*b : (l+1)*b]
		if a.sr() {
			clear(u)
			if a.name == "nowinner" {
				for t := s; t < s+a.q; t++ {
					for j, v := range f.m[t*b : (t+1)*b] {
						u[j] += uint64(v)
					}
				}
				a.idxRead += b * a.q
				continue
			}
			a.touched = a.touched[:0]
			a.low = a.low[:0]
			for t := s; t < s+a.q; t++ {
				m := f.m[t*b : (t+1)*b]
				w := f.w[t*b : (t+1)*b]
				for j, v := range m {
					u[j] += uint64(v)
					if v == 0 {
						continue
					}
					i := w[j]
					if a.lo[i] == 0 {
						a.touched = append(a.touched, i)
					}
					a.lo[i] += v
				}
			}
			for _, i := range a.touched {
				v := a.lo[i]
				if len(a.low) < a.k || uint64(v) > a.low[0].s {
					a.low = put(a.low, a.k, P{uint64(v), int(i)})
				}
				a.lo[i] = 0
			}
			if len(a.low) == a.k {
				a.cutoff = max(a.cutoff, a.low[0].s)
			}
			a.idxRead += 2 * b * a.q
		} else {
			if f.cm != nil {
				for j := range u {
					u[j] = f.cm[(s+a.q)*b+j] - f.cm[s*b+j]
				}
			} else {
				for j := range u {
					u[j] = uint64(f.m[(s+a.q)*b+j] - f.m[s*b+j])
				}
			}
			a.idxRead += 2 * b
		}
	}
}
func (a *A) verify(i, s int, threshold uint64) {
	for l := 1; l < a.d; l++ {
		if a.up[l*a.b+int(a.tabs[l].which[i])] < threshold {
			return
		}
	}
	a.read += a.q
	v := sum(a.x[i*a.t+s : i*a.t+s+a.q])
	if len(a.h) < a.k || v >= a.h[0].s {
		a.h = put(a.h, a.k, P{v, i})
	}
}
func (a *A) group(j, s int, threshold uint64) {
	a.visited++
	if a.contiguous() {
		for i := j * a.g; i < min(a.n, (j+1)*a.g); i++ {
			a.verify(i, s, threshold)
		}
	} else {
		f := &a.tabs[0]
		for _, i := range f.ids[f.off[j]:f.off[j+1]] {
			a.verify(int(i), s, threshold)
		}
	}
}
func (a *A) query(s int) []P {
	a.h = a.h[:0]
	a.read = 0
	a.visited = 0
	a.idxRead = 0
	switch a.name {
	case "scan":
		a.read = a.q * a.n
		for i := 0; i < a.n; i++ {
			v := sum(a.x[i*a.t+s : i*a.t+s+a.q])
			if len(a.h) < a.k || v > a.h[0].s {
				a.h = put(a.h, a.k, P{v, i})
			}
		}
	case "prefix":
		a.idxRead = a.n * 2
		u := a.pref[(s+a.q)*a.n : (s+a.q+1)*a.n]
		l := a.pref[s*a.n : (s+1)*a.n]
		for i, v := range u {
			z := uint64(v - l[i])
			if len(a.h) < a.k || z > a.h[0].s {
				a.h = put(a.h, a.k, P{z, i})
			}
		}
	default:
		a.bounds(s)
		if a.name == "stream" || a.name == "nowinner" {
			for j, v := range a.up[:a.b] {
				if len(a.h) < a.k || v >= a.h[0].s {
					a.group(j, s, 0)
				}
			}
		} else if a.sr() {
			for j, v := range a.up[:a.b] {
				if v >= a.cutoff || a.name == "nofilter" {
					a.group(j, s, a.cutoff)
				}
			}
		} else {
			h := a.queue[:a.b]
			for j, v := range a.up[:a.b] {
				h[j] = P{v, j}
			}
			for j := len(h)/2 - 1; j >= 0; j-- {
				down(h, j, true)
			}
			for len(h) > 0 {
				v := h[0]
				cut := uint64(0)
				if len(a.h) == a.k {
					cut = a.h[0].s
				}
				if v.s < cut {
					break
				}
				a.group(v.i, s, cut)
				h[0] = h[len(h)-1]
				h = h[:len(h)-1]
				if len(h) > 0 {
					down(h, 0, true)
				}
			}
		}
	}
	slices.SortFunc(a.h, cmp)
	return a.h
}
func cmp(a, b P) int {
	if better(a, b) {
		return -1
	}
	if better(b, a) {
		return 1
	}
	return 0
}

// Independent reference: scalar uint64 sums followed by full lexicographic sort.
func truth(c C, x []U, s int) ([]uint64, []P) {
	sums := make([]uint64, c.n)
	all := make([]P, c.n)
	for i := range sums {
		for _, v := range x[i*c.t+s : i*c.t+s+c.q] {
			sums[i] += uint64(v)
		}
		all[i] = P{sums[i], i}
	}
	slices.SortFunc(all, func(a, b P) int {
		if a.s == b.s {
			return a.i - b.i
		}
		return int(b.s) - int(a.s)
	})
	return sums, slices.Clone(all[:c.k])
}
func (a *A) quality(s int, v []uint64, ans []P) (float64, float64, float64, float64) {
	if !a.sr() || a.name == "nowinner" {
		return -1, -1, -1, -1
	}
	l := make([]uint64, a.n)
	tmp := make([]uint64, a.n)
	for _, f := range a.tabs {
		clear(tmp)
		for p := s * a.b; p < (s+a.q)*a.b; p++ {
			tmp[f.w[p]] += uint64(f.m[p])
		}
		for i, x := range tmp {
			l[i] = max(l[i], x)
		}
	}
	var sl, su, ss, wl, ws float64
	for i, y := range v {
		u := ^uint64(0)
		for z, f := range a.tabs {
			j := i / a.g
			if f.which != nil {
				j = int(f.which[i])
			}
			u = min(u, a.up[z*a.b+j])
		}
		if y < l[i] || y > u {
			panic("invalid bounds")
		}
		ss += float64(y)
		sl += float64(l[i])
		su += float64(u)
	}
	for _, p := range ans {
		wl += float64(l[p.i])
		ws += float64(p.s)
	}
	return sl / max(1, ss), ss / max(1, su), wl / max(1, ws), float64(a.cutoff) / max(1, float64(ans[len(ans)-1].s))
}

type mapping struct {
	f   *os.File
	buf []byte
}

func mapped(v []U) ([]U, mapping) {
	f, e := os.CreateTemp("", "rank")
	must(e)
	must(os.Remove(f.Name()))
	b := unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), len(v)*4)
	_, e = f.Write(b)
	must(e)
	must(f.Sync())
	p, e := syscall.Mmap(int(f.Fd()), 0, len(b), syscall.PROT_READ, syscall.MAP_SHARED)
	must(e)
	return unsafe.Slice((*U)(unsafe.Pointer(&p[0])), len(v)), mapping{f, p}
}
func (m mapping) evict() float64 {
	must(syscall.Madvise(m.buf, syscall.MADV_DONTNEED))
	_, _, e := syscall.Syscall6(syscall.SYS_FADVISE64, m.f.Fd(), 0, 0, 4, 0, 0)
	if e != 0 {
		panic(e)
	}
	pages := make([]byte, (len(m.buf)+4095)/4096)
	_, _, e = syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&m.buf[0])), uintptr(len(m.buf)), uintptr(unsafe.Pointer(&pages[0])))
	if e != 0 {
		panic(e)
	}
	n := 0
	for _, v := range pages {
		n += int(v & 1)
	}
	return float64(n) / float64(len(pages))
}
func cpu() (int64, int64) {
	var u syscall.Rusage
	must(syscall.Getrusage(syscall.RUSAGE_THREAD, &u))
	var ts syscall.Timespec
	_, _, e := syscall.Syscall(syscall.SYS_CLOCK_GETTIME, 3, uintptr(unsafe.Pointer(&ts)), 0)
	if e != 0 {
		panic(e)
	}
	return ts.Nano(), u.Majflt
}
func setup(c C, x []U, name string) *A {
	d := 1
	switch name {
	case "scan", "prefix":
		d = 0
	case "cm2", "sr2":
		d = 2
	case "sr4":
		d = 4
	}
	a := &A{C: c, x: x, name: name, b: (c.n + c.g - 1) / c.g, d: d}
	return a
}
func run(c C, reps int, disk bool, names []string) {
	runtime.GC()
	x := data(c)
	rng := rand.New(rand.NewSource(c.seed + 1234))
	algs := make([]*A, 0)
	maps := map[string]mapping{}
	if disk {
		var m mapping
		x, m = mapped(x)
		maps["raw"] = m
	}
	for _, z := range rng.Perm(len(names)) {
		a := setup(c, x, names[z])
		algs = append(algs, a)
		runtime.GC()
		t := time.Now()
		a.init()
		a.ingest(0, c.t-8)
		mid := time.Now()
		a.ingest(c.t-8, c.t)
		end := time.Now()
		a.scratch()
		work := 16*(cap(a.h)+cap(a.queue)+cap(a.low)) + 4*(cap(a.lo)+cap(a.touched)) + 8*len(a.up)
		fmt.Fprintf(build, "%s,%s,%d,%d,%d,%d,%d,%d,%s,%d,%d,%d,%d,%d,%d\n", c.label, c.dist, c.n, c.t, c.q, c.k, c.g, c.seed, a.name, a.b, a.d, a.size(), work, end.Sub(t).Nanoseconds(), end.Sub(mid).Nanoseconds())
		if disk && a.name == "prefix" {
			var m mapping
			a.pref, m = mapped(a.pref)
			maps["prefix"] = m
		}
	}
	runtime.GC()
	for trial := -1; trial < reps; trial++ {
		s := rng.Intn(c.t - c.q + 1)
		sums, ans := truth(c, x, s)
		if c.n >= 100000 && trial%5 == 0 {
			runtime.GC()
		}
		for _, z := range rng.Perm(len(algs)) {
			a := algs[z]
			modes := []string{"ram"}
			if disk {
				modes = []string{"evict", "warm"}
			}
			for _, mode := range modes {
				res := -1.0
				if mode == "evict" {
					id := "raw"
					if a.name == "prefix" {
						id = "prefix"
					}
					res = maps[id].evict()
				}
				batch := 1
				if !disk && c.n <= 1100 {
					batch = 30
				}
				u, f := cpu()
				start := time.Now()
				for iter := 0; iter < batch; iter++ {
					a.query(s)
				}
				ns := time.Since(start).Nanoseconds()
				u2, f2 := cpu()
				if !slices.Equal(ans, a.h) {
					panic(fmt.Sprint(c, a.name, trial, a.h[0], ans[0]))
				}
				if trial < 0 {
					continue
				}
				l, q, w, r := a.quality(s, sums, ans)
				frac := -1.0
				if a.d > 0 {
					frac = 1 - float64(a.visited)/float64(a.b)
				}
				pruned := 1 - float64(a.read)/float64(c.n*c.q)
				if a.name == "prefix" {
					pruned = 0
				}
				fmt.Printf("%s,%s,%d,%d,%d,%d,%d,%d,%s,%s,%d,%d,%d,%d,%d,%d,%d,%.8f,%.8f,%.8f,%.8f,%.8f,%.8f,%d,%.6f,%d,%d\n", c.label, c.dist, c.n, c.t, c.q, c.k, c.g, c.seed, a.name, mode, trial, s, batch, ns/int64(batch), (u2-u)/int64(batch), a.read, a.idxRead, pruned, frac, l, q, w, r, a.cutoff, res, f2-f, ans[c.k-1].s)
			}
		}
	}
	for _, m := range maps {
		must(syscall.Munmap(m.buf))
		must(m.f.Close())
	}
}

var build *os.File

func main() {
	runtime.GOMAXPROCS(1)
	runtime.LockOSThread()
	debug.SetGCPercent(-1)
	var err error
	build, err = os.Create(os.Args[1] + ".build.csv")
	must(err)
	defer build.Close()
	fmt.Fprintln(build, "suite,dist,n,t,q,k,g,seed,algo,b,d,index_bytes,scratch_bytes,build_ns,append8_ns")
	fmt.Println("suite,dist,n,t,q,k,g,seed,algo,mode,trial,start,batch,ns,cpu_ns,raw_reads,index_reads,prune,bucket_prune,lower,upper,top_lower,tau_ratio,tau,resident,major_faults,kth")
	all := []string{"scan", "prefix", "block", "cm2", "hashmax", "sr", "sr2", "contig", "sr4"}
	for _, seed := range []int64{17, 101, 619} {
		base := C{"main", "zipf1", 10000, 128, 64, 10, 32, seed}
		switch os.Args[1] {
		case "ablation":
			for _, dist := range []string{"zipf1", "lognormal", "persistent", "rotate1", "uniform", "burst"} {
				c := base
				c.dist = dist
				c.label = "ablation"
				run(c, 40, false, []string{"sr", "nofilter", "nowinner", "contig", "sum1", "hashmax", "block", "stream", "cm2", "sr2"})
			}
		case "main":
			for _, dist := range []string{"zipf1", "uniform", "noise", "lognormal", "zipf06", "zipf14", "persistent", "rotate32", "rotate8", "rotate1", "burst", "seasonal", "sparse90", "sparse99", "adversary", "striped", "clustered"} {
				c := base
				c.dist = dist
				run(c, 40, false, all)
			}
		case "scale":
			for _, n := range []int{1000, 10000, 100000, 1000000} {
				for _, dist := range []string{"zipf1", "uniform"} {
					c := C{"scale", dist, n, 64, 48, 10, 32, seed}
					rep := 40
					if n == 1000000 {
						rep = 10
					}
					run(c, rep, false, all[:8])
				}
			}
		case "grid":
			for _, dist := range []string{"zipf1", "lognormal", "rotate8"} {
				for _, g := range []int{4, 8, 16, 32, 64, 128, 256, 512} {
					c := base
					c.dist = dist
					c.g = g
					c.label = "width"
					run(c, 16, false, all)
				}
				for _, k := range []int{1, 10, 100, 1000} {
					for _, q := range []int{1, 8, 32, 128} {
						c := base
						c.dist = dist
						c.k = k
						c.q = q
						c.label = "window"
						run(c, 12, false, all[:8])
					}
				}
			}
		case "real":
			for _, k := range []int{1, 10, 100, 1000} {
				for _, q := range []int{12, 96, 384} {
					run(C{"real", "smd", 1064, 512, q, k, 16, seed}, 40, false, all)
				}
			}
		case "disk":
			for _, dist := range []string{"zipf1", "uniform", "persistent"} {
				run(C{"disk", dist, 100000, 128, 64, 10, 32, seed}, 10, true, all[:8])
			}
		case "long":
			for _, t := range []int{64, 256, 512} {
				for _, dist := range []string{"zipf1", "uniform"} {
					run(C{"long", dist, 10000, t, t * 3 / 4, 10, 32, seed}, 24, false, all)
				}
			}
		case "smoke":
			run(base, 3, false, all)
		default:
			panic("unknown suite")
		}
	}
}
