package solution

import (
	"sync"
	"testing"
)

func TestВашаФамилияВозвращаетМестоВСписке(t *testing.T) {
	if got := Answer(); got != 42 {
		t.Fatalf("получено %d, ожидалось 42", got)
	}
}

func TestSpinLock(t *testing.T) {
	var lock SpinLock
	var counter int
	var wg sync.WaitGroup

	threads := 8
	iterations := 10000

	for i := 0; i < threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				lock.Lock()
				counter++
				lock.Unlock()
			}
		}()
	}

	wg.Wait()

	expected := threads * iterations
	if counter != expected {
		t.Fatalf("Ожидали %d, получили %d (потеряны инкременты)", expected, counter)
	}
}
