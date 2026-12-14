package upload

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryManager_execute_success(t *testing.T) {
	rm := newRetryManager(DefaultRetryConfig())
	calls := 0
	err := rm.execute(context.Background(), func(context.Context) error {
		calls++
		return nil
	})
	if err != nil || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestRetryManager_execute_retries(t *testing.T) {
	rm := newRetryManager(RetryConfig{MaxAttempts: 3, InitialDelay: time.Millisecond, MaxDelay: time.Millisecond, Multiplier: 1})
	calls := 0
	err := rm.execute(context.Background(), func(context.Context) error {
		calls++
		if calls < 3 {
			return errors.New("fail")
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestRetryManager_execute_allFail(t *testing.T) {
	rm := newRetryManager(RetryConfig{MaxAttempts: 2, InitialDelay: time.Millisecond, MaxDelay: time.Millisecond, Multiplier: 1})
	err := rm.execute(context.Background(), func(context.Context) error { return errors.New("always") })
	if err == nil {
		t.Fatal()
	}
}

func TestRetryManager_execute_context(t *testing.T) {
	rm := newRetryManager(DefaultRetryConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := rm.execute(ctx, func(context.Context) error { return errors.New("x") })
	if err != context.Canceled {
		t.Fatal(err)
	}
}

func TestRetryManager_jitter(t *testing.T) {
	rm := newRetryManager(DefaultRetryConfig())
	d := rm.jitter(time.Second)
	if d <= 0 {
		t.Fatal(d)
	}
}

func TestNormalizeRetry(t *testing.T) {
	r := RetryConfig{}
	normalizeRetry(&r)
	if r.MaxAttempts != 3 {
		t.Fatal(r)
	}
	r2 := RetryConfig{MaxAttempts: 1, InitialDelay: 0, MaxDelay: 0, Multiplier: 0}
	normalizeRetry(&r2)
	if r2.InitialDelay <= 0 || r2.Multiplier <= 0 {
		t.Fatal(r2)
	}
}

func TestSleepContext(t *testing.T) {
	if err := sleepContext(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	if err := sleepContext(context.Background(), time.Millisecond); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleepContext(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if err := sleepContext(ctx, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("zero-delay canceled err = %v", err)
	}
}

func TestRetryManagerCancelDuringSleep(t *testing.T) {
	rm := newRetryManager(RetryConfig{MaxAttempts: 3, InitialDelay: time.Hour, MaxDelay: time.Hour, Multiplier: 1})
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	done := make(chan error, 1)
	go func() {
		done <- rm.execute(ctx, func(context.Context) error {
			calls++
			cancel()
			return errors.New("fail")
		})
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) || calls != 1 {
			t.Fatalf("err=%v calls=%d", err, calls)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("execute did not honor ctx during backoff")
	}
}

func TestRetryManagerBackoffCaps(t *testing.T) {
	rm := newRetryManager(RetryConfig{MaxAttempts: 4, InitialDelay: 10 * time.Millisecond, MaxDelay: 25 * time.Millisecond, Multiplier: 10})
	var delays []time.Duration
	rm.sleep = func(_ context.Context, d time.Duration) error { delays = append(delays, d); return nil }
	rm.int64n = func(int64) int64 { return 0 }
	_ = rm.execute(context.Background(), func(context.Context) error { return errors.New("x") })
	if len(delays) != 3 {
		t.Fatalf("delays = %v", delays)
	}
	for _, d := range delays {
		if d > 25*time.Millisecond+25*time.Millisecond/5 {
			t.Fatalf("delay %v exceeds cap (delays=%v)", d, delays)
		}
	}
}

func TestRetryJitterBounds(t *testing.T) {
	rm := newRetryManager(DefaultRetryConfig())
	if rm.jitter(0) != 0 {
		t.Fatal("zero delay")
	}
	for i := 0; i < 200; i++ {
		d := rm.jitter(time.Second)
		if d < 800*time.Millisecond || d >= 1200*time.Millisecond {
			t.Fatalf("jitter %v out of [0.8s,1.2s)", d)
		}
	}
	if d := rm.jitter(3); d <= 0 {
		t.Fatalf("tiny delay jitter %v", d)
	}
}
