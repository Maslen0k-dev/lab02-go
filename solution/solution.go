package solution

import (
	"runtime"
	"sync/atomic"
)

func Answer() uint64 {
	return 42
}

type SpinLock struct {
	state int32
}

func (s *SpinLock) Lock() {
	backoff := 1
	for {
		for atomic.LoadInt32(&s.state) == 1 {
			for i := 0; i < backoff; i++ {
				runtime.Gosched()
			}
			if backoff < 1024 {
				backoff *= 2
			}
		}
		if atomic.SwapInt32(&s.state, 1) == 0 {
			return
		}
	}
}

func (s *SpinLock) Unlock() {
	atomic.StoreInt32(&s.state, 0)
}

type Mutex struct {
	state int32
	ch    chan struct{}
}

func NewMutex() *Mutex {
	return &Mutex{
		ch: make(chan struct{}, 1),
	}
}

func (m *Mutex) Lock() {
	if atomic.CompareAndSwapInt32(&m.state, 0, 1) {
		return
	}

	for {
		old := atomic.SwapInt32(&m.state, 2)
		if old == 0 {
			return
		}
		<-m.ch
	}
}

func (m *Mutex) Unlock() {
	if atomic.SwapInt32(&m.state, 0) == 2 {
		select {
		case m.ch <- struct{}{}:
		default:
		}
	}
}

const (
	writerBit  = 0x80000000
	readerMask = 0x7FFFFFFF
)

type RWLock struct {
	state   uint32
	writers int32
}

func (rw *RWLock) RLock() {
	for {
		for atomic.LoadInt32(&rw.writers) > 0 || (atomic.LoadUint32(&rw.state)&writerBit != 0) {
			runtime.Gosched()
		}

		state := atomic.LoadUint32(&rw.state)
		if state&writerBit == 0 {
			if atomic.CompareAndSwapUint32(&rw.state, state, state+1) {
				return
			}
		}
	}
}

func (rw *RWLock) RUnlock() {
	atomic.AddUint32(&rw.state, ^uint32(0))
}

func (rw *RWLock) Lock() {
	atomic.AddInt32(&rw.writers, 1)

	for {
		if atomic.CompareAndSwapUint32(&rw.state, 0, writerBit) {
			break
		}
		runtime.Gosched()
	}

	atomic.AddInt32(&rw.writers, -1)
}

func (rw *RWLock) Unlock() {
	atomic.StoreUint32(&rw.state, 0)
}

func (m *Mutex) TryLock() bool {
	return atomic.CompareAndSwapInt32(&m.state, 0, 1)
}

func (rw *RWLock) TryLock() bool {
	if atomic.LoadInt32(&rw.writers) == 0 {
		return atomic.CompareAndSwapUint32(&rw.state, 0, writerBit)
	}
	return false
}

func (rw *RWLock) TryRLock() bool {
	for {
		if atomic.LoadInt32(&rw.writers) > 0 {
			return false
		}

		state := atomic.LoadUint32(&rw.state)
		if state&writerBit != 0 {
			return false
		}

		if atomic.CompareAndSwapUint32(&rw.state, state, state+1) {
			return true
		}
	}
}
