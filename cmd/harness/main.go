// Единая точка входа для автоматической проверки.
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"pp/lab/solution"
)

func usage() {
	fmt.Fprint(os.Stderr, `Использование: harness <команда> [аргументы]

Работа №2 должна поддерживать команды:
  info
  mutex <T> <N> [mutex|spin|std]
  trylock
  rwlock <R> <W> <N>
  rw-parallel <R> <hold_us>
  rw-nostarve <R> <duration_ms>
  stress <T> <N>
  bench <impl> <T> <N>
`)
}

func arg(rest []string, index int, what string, fallback uint64) (uint64, error) {
	if index >= len(rest) {
		return fallback, nil
	}
	value, err := strconv.ParseUint(rest[index], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("аргумент %s: ожидалось целое число, получено %q", what, rest[index])
	}
	return value, nil
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return fmt.Errorf("не указана команда")
	}
	command, rest := args[0], args[1:]

	switch command {
	case "info":
		fmt.Println(`{"lab":2,"language":"Go"}`)

	case "answer":
		threads, err := arg(rest, 0, "threads", 1)
		if err != nil {
			return err
		}
		fmt.Printf(`{"threads":%d,"answer":%d}`+"\n", threads, solution.Answer())

	case "mutex":
		threads, err := arg(rest, 0, "T", 4)
		if err != nil {
			return err
		}
		iterations, err := arg(rest, 1, "N", 10000)
		if err != nil {
			return err
		}

		lockType := "mutex"
		if len(rest) > 2 {
			lockType = rest[2]
		}

		var mu sync.Locker
		switch lockType {
		case "spin":
			mu = &solution.SpinLock{}
		case "std":
			mu = &sync.Mutex{}
		case "mutex":
			mu = solution.NewMutex()
		default:
			return fmt.Errorf("неизвестный тип блокировки: %s", lockType)
		}

		var counter uint64 = 0
		var wg sync.WaitGroup
		startTime := time.Now()

		for i := uint64(0); i < threads; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := uint64(0); j < iterations; j++ {
					mu.Lock()
					counter++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		duration := time.Since(startTime)

		fmt.Printf(`{"threads":%d,"iterations":%d,"type":"%s","expected":%d,"actual":%d,"time_ms":%d}`+"\n",
			threads, iterations, lockType, threads*iterations, counter, duration.Milliseconds())

	case "rwlock":
		readers, err := arg(rest, 0, "R", 4)
		if err != nil {
			return err
		}
		writers, err := arg(rest, 1, "W", 2)
		if err != nil {
			return err
		}
		iterations, err := arg(rest, 2, "N", 10000)
		if err != nil {
			return err
		}

		var rw solution.RWLock
		var counter uint64 = 0
		var wg sync.WaitGroup
		startTime := time.Now()

		for i := uint64(0); i < writers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := uint64(0); j < iterations; j++ {
					rw.Lock()
					counter++
					rw.Unlock()
				}
			}()
		}

		for i := uint64(0); i < readers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := uint64(0); j < iterations; j++ {
					rw.RLock()
					_ = counter
					rw.RUnlock()
				}
			}()
		}

		wg.Wait()
		duration := time.Since(startTime)

		expected := writers * iterations
		fmt.Printf(`{"readers":%d,"writers":%d,"iterations":%d,"expected":%d,"actual":%d,"time_ms":%d}`+"\n",
			readers, writers, iterations, expected, counter, duration.Milliseconds())

	case "trylock":
		m := solution.NewMutex()
		success1 := m.TryLock()
		success2 := m.TryLock()
		m.Unlock()

		rw := &solution.RWLock{}
		rSuccess1 := rw.TryLock()
		rSuccess2 := rw.TryRLock()
		rw.Unlock()

		rwSuccess3 := rw.TryRLock()
		rw.RUnlock()

		fmt.Printf(`{"mutex_first":%t,"mutex_second":%t,"rw_write":%t,"rw_read_while_write":%t,"rw_read_after":%t}`+"\n",
			success1, success2, rSuccess1, rSuccess2, rwSuccess3)

	case "rw-parallel":
		readers, err := arg(rest, 0, "R", 4)
		if err != nil {
			return err
		}
		holdUs, err := arg(rest, 1, "hold_us", 100000)
		if err != nil {
			return err
		}

		var rw solution.RWLock
		var wg sync.WaitGroup
		startTime := time.Now()

		for i := uint64(0); i < readers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				rw.RLock()
				time.Sleep(time.Duration(holdUs) * time.Microsecond)
				rw.RUnlock()
			}()
		}
		wg.Wait()
		duration := time.Since(startTime)

		expectedSequential := int64(readers*holdUs) / 1000
		parallel := duration.Milliseconds() < expectedSequential/2

		fmt.Printf(`{"readers":%d,"hold_us":%d,"total_time_ms":%d,"is_parallel":%t}`+"\n",
			readers, holdUs, duration.Milliseconds(), parallel)

	case "rw-nostarve":
		readers, err := arg(rest, 0, "R", 4)
		if err != nil {
			return err
		}
		durationMs, err := arg(rest, 1, "duration_ms", 1000)
		if err != nil {
			return err
		}

		var rw solution.RWLock
		var wg sync.WaitGroup
		var dummy int
		stopTime := time.Now().Add(time.Duration(durationMs) * time.Millisecond)

		for i := uint64(0); i < readers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for time.Now().Before(stopTime) {
					rw.RLock()
					_ = dummy
					rw.RUnlock()
				}
			}()
		}

		time.Sleep(20 * time.Millisecond)

		startWrite := time.Now()
		rw.Lock()
		writeWait := time.Since(startWrite)
		rw.Unlock()
		wg.Wait()

		starved := writeWait.Milliseconds() > int64(durationMs)/2
		fmt.Printf(`{"readers":%d,"duration_ms":%d,"write_wait_ms":%d,"starved":%t}`+"\n",
			readers, durationMs, writeWait.Milliseconds(), starved)

	case "stress":
		threads, err := arg(rest, 0, "T", 16)
		if err != nil {
			return err
		}
		iterations, err := arg(rest, 1, "N", 10000)
		if err != nil {
			return err
		}

		var rw solution.RWLock
		var counter uint64
		var wg sync.WaitGroup
		startTime := time.Now()

		for i := uint64(0); i < threads; i++ {
			wg.Add(1)
			go func(id uint64) {
				defer wg.Done()
				for j := uint64(0); j < iterations; j++ {
					if id%2 == 0 {
						rw.RLock()
						_ = counter
						rw.RUnlock()
					} else {
						rw.Lock()
						counter++
						rw.Unlock()
					}
				}
			}(i)
		}
		wg.Wait()
		duration := time.Since(startTime)

		fmt.Printf(`{"threads":%d,"iterations":%d,"counter":%d,"time_ms":%d}`+"\n",
			threads, iterations, counter, duration.Milliseconds())

	case "bench":
		if len(rest) < 1 {
			return fmt.Errorf("не указана реализация: std, spin или mutex")
		}
		impl := rest[0]
		threads, err := arg(rest, 1, "T", 4)
		if err != nil {
			return err
		}
		iterations, err := arg(rest, 2, "N", 100000)
		if err != nil {
			return err
		}

		var mu sync.Locker
		switch impl {
		case "spin":
			mu = &solution.SpinLock{}
		case "mutex":
			mu = solution.NewMutex()
		case "std":
			mu = &sync.Mutex{}
		default:
			return fmt.Errorf("неизвестная реализация: %s", impl)
		}

		var counter uint64
		var wg sync.WaitGroup
		startTime := time.Now()

		for i := uint64(0); i < threads; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := uint64(0); j < iterations; j++ {
					mu.Lock()
					counter++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		duration := time.Since(startTime)

		totalOps := threads * iterations
		nsPerOp := duration.Nanoseconds() / int64(totalOps)

		fmt.Printf(`{"impl":"%s","threads":%d,"iterations":%d,"ns_per_op":%d}`+"\n",
			impl, threads, iterations, nsPerOp)

	default:
		usage()
		return fmt.Errorf("неизвестная команда: %s", command)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "ошибка: %v\n", err)
		os.Exit(2)
	}
}
