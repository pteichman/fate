package fate

import (
	"sync"
	"testing"
)

func TestPrng_Next(t *testing.T) {
	r := &prng{1}

	seen := make(map[uint64]bool)
	for i := 0; i < 1000; i++ {
		v := r.Next()
		if v == 0 {
			t.Fatal("Next() returned 0")
		}
		if seen[v] {
			t.Fatalf("Next() returned duplicate value %d on iteration %d", v, i)
		}
		seen[v] = true
	}
}

func TestPrng_Intn(t *testing.T) {
	r := &prng{42}

	for i := 0; i < 1000; i++ {
		v := r.Intn(10)
		if v < 0 || v >= 10 {
			t.Fatalf("Intn(10) => %d, out of range [0, 10)", v)
		}
	}
}

func TestPrng_ZeroSeedRecovery(t *testing.T) {
	// xorshift with seed 0 would produce 0 forever without the
	// recovery constant. Verify the PRNG handles this.
	r := &prng{0}
	v := r.Next()
	if v == 0 {
		t.Fatal("Next() returned 0 from zero seed")
	}
}

func TestPrng_Concurrent(t *testing.T) {
	r := &prng{42}

	const goroutines = 10
	const iterations = 1000

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				v := r.Next()
				if v == 0 {
					t.Errorf("Next() returned 0")
					return
				}
				r.Intn(100)
			}
		}()
	}

	wg.Wait()
}
