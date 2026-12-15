package main

import (
	"fmt"
	"math/rand"
	"os"
	"slices"
	"testing"
	"time"
	"unsafe"
)

func TestStreaming(t *testing.T) {
	if unsafe.Sizeof(Record{}) != 8 || unsafe.Sizeof(State{}) != 12 {
		t.Fatal("unexpected layout")
	}
	rng := rand.New(rand.NewSource(980))
	for _, g := range []int{1, 3, 31, 512} {
		c := C{"", "", 1027, 100, 1, 100, g, 0}
		x := make([]U, c.n*c.t)
		a := buildPacked(c, x)
		e := NewEncoder(c.n, g)
		for s := 0; s < c.t; s++ {
			for _, i := range rng.Perm(c.n) {
				v := rng.Intn(100)
				if s < 50 && i%g == g-1 {
					v = 1000
				}
				if s >= 80 {
					v = 0
				}
				x[i*c.t+s] = U(v)
				if v != 0 {
					e.Add(i, U(v))
				}
			}
			e.EndBin(a.rows[s*a.b:])
		}
		ref := buildPacked(c, x)
		if !slices.Equal(ref.rows, a.rows) {
			t.Fatal("order dependent")
		}
		for j := 0; j < 100; j++ {
			c.q = rng.Intn(c.t) + 1
			c.k = rng.Intn(100) + 1
			a.q = c.q
			a.k = c.k
			s := rng.Intn(c.t - c.q + 1)
			_, ans := truth(c, x, s)
			if !slices.Equal(ans, a.query(s)) {
				t.Fatal(c, s)
			}
		}
	}
}
func TestSaturation(t *testing.T) {
	e := NewEncoder(2, 2)
	row := make([]Record, 1)
	for i := 0; i < 33000; i++ {
		e.Add(1, 9)
		e.Add(0, 3)
		e.EndBin(row)
	}
	if row[0].Meta>>9&32767 != 32767 || row[0].Meta>>24 != 85 {
		t.Fatal(row)
	}
	e.Add(0, 7)
	e.EndBin(row)
	if row[0].Meta != 512 {
		t.Fatal("run reset")
	}
}
func TestOverflow(t *testing.T) {
	e := NewEncoder(2, 2)
	row := make([]Record, 1)
	e.Add(0, ^U(0))
	e.Add(1, ^U(0))
	e.EndBin(row)
	if row[0].Meta>>24 != 255 {
		t.Fatal("ratio overflow")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no overflow guard")
		}
	}()
	e.Add(0, 1)
	e.EndBin(row)
}
func TestIngest(t *testing.T) {
	if os.Getenv("INGEST") == "" {
		t.Skip()
	}
	f, err := os.Create("ingest.csv")
	must(err)
	defer f.Close()
	fmt.Fprintln(f, "n,g,rep,ns,checksum")
	for _, n := range []int{10000, 100000} {
		for _, g := range []int{32, 128, 512} {
			e := NewEncoder(n, g)
			row := make([]Record, len(e.buf))
			vals := make([]U, n)
			rng := rand.New(rand.NewSource(123))
			for i := range vals {
				vals[i] = U(rng.Intn(10000))
			}
			for rep := -1; rep < 9; rep++ {
				start := time.Now()
				var checksum U
				for step := 0; step < 128; step++ {
					for i, v := range vals {
						e.Add(i, v)
					}
					e.EndBin(row)
					checksum ^= row[step%len(row)].Prefix
				}
				ns := time.Since(start).Nanoseconds()
				if rep >= 0 {
					fmt.Fprintf(f, "%d,%d,%d,%d,%d\n", n, g, rep, ns, checksum)
				}
			}
		}
	}
}
