package tasks

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func engineTestStore(t *testing.T) *Store {
	t.Helper()
	s, _ := newTestStore(t)
	s.Now = time.Now
	s.Jitter = func(time.Duration) time.Duration { return 0 }
	return s
}

func waitJobState(t *testing.T, s *Store, id string, want string, timeout time.Duration) *Job {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		j, err := s.Get(context.Background(), id)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if j.State == want {
			return j
		}
		if time.Now().After(deadline) {
			t.Fatalf("job state=%s want=%s after %s", j.State, want, timeout)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestWorkerRetriesThenSucceeds(t *testing.T) {
	ctx := context.Background()
	s := engineTestStore(t)
	var calls atomic.Int32
	eng := NewEngine(s, 1)
	eng.PollInterval = 5 * time.Millisecond
	if err := eng.Register("analyze", func(ctx context.Context, j Job) error {
		if calls.Add(1) == 1 {
			return &TaskError{Cause: errors.New("temporary 503"), Retryable: true, RetryAfter: 25 * time.Millisecond}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	id, _, err := s.Enqueue(ctx, "analyze", "wt:retry", `{}`, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = eng.Stop(c)
	}()
	j := waitJobState(t, s, id, "succeeded", 3*time.Second)
	if j.Attempts != 2 || calls.Load() != 2 {
		t.Fatalf("attempts=%d calls=%d", j.Attempts, calls.Load())
	}
}

func TestWorkerCancelAndPauseInterruptActiveHandler(t *testing.T) {
	ctx := context.Background()
	s := engineTestStore(t)
	started := make(chan string, 4)
	eng := NewEngine(s, 1)
	eng.PollInterval = 5 * time.Millisecond
	if err := eng.Register("review", func(ctx context.Context, j Job) error {
		started <- j.ID
		<-ctx.Done()
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = eng.Stop(c)
	}()

	id1, _, _ := s.Enqueue(ctx, "review", "wt:cancel", `{}`, time.Time{})
	select {
	case got := <-started:
		if got != id1 {
			t.Fatalf("started %s want %s", got, id1)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancel handler not started")
	}
	if err := eng.CancelJob(ctx, id1); err != nil {
		t.Fatal(err)
	}
	waitJobState(t, s, id1, "cancelled", 2*time.Second)

	id2, _, _ := s.Enqueue(ctx, "review", "wt:pause", `{}`, time.Time{})
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("pause handler not started")
	}
	if err := eng.PauseJob(ctx, id2); err != nil {
		t.Fatal(err)
	}
	p := waitJobState(t, s, id2, "paused", 2*time.Second)
	if !p.Paused || p.Attempts != 0 {
		t.Fatalf("paused job: %+v", p)
	}
	if err := eng.ResumeJob(ctx, id2); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("resumed handler not started")
	}
	if err := eng.CancelJob(ctx, id2); err != nil {
		t.Fatal(err)
	}
	waitJobState(t, s, id2, "cancelled", 2*time.Second)
}

func TestWorkerShutdownRequeuesAndSecondEngineResumes(t *testing.T) {
	ctx := context.Background()
	s := engineTestStore(t)
	started := make(chan struct{}, 1)
	eng1 := NewEngine(s, 1)
	eng1.PollInterval = 5 * time.Millisecond
	_ = eng1.Register("rebuild", func(ctx context.Context, j Job) error {
		started <- struct{}{}
		<-ctx.Done()
		return ctx.Err()
	})
	id, _, _ := s.Enqueue(ctx, "rebuild", "wt:shutdown", `{}`, time.Time{})
	if err := eng1.Start(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not start")
	}
	stopCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	if err := eng1.Stop(stopCtx); err != nil {
		t.Fatalf("stop: %v", err)
	}
	cancel()
	j, _ := s.Get(ctx, id)
	if j.State != "queued" || j.Attempts != 0 || j.LeaseToken != "" {
		t.Fatalf("shutdown release wrong: %+v", j)
	}

	// Simulate next launch: a fresh worker resumes and completes the same job.
	eng2 := NewEngine(s, 1)
	eng2.PollInterval = 5 * time.Millisecond
	_ = eng2.Register("rebuild", func(ctx context.Context, j Job) error { return nil })
	if err := eng2.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		c, cc := context.WithTimeout(context.Background(), 2*time.Second)
		defer cc()
		_ = eng2.Stop(c)
	}()
	waitJobState(t, s, id, "succeeded", 2*time.Second)
}

func TestWorkerConcurrencyLimit(t *testing.T) {
	ctx := context.Background()
	s := engineTestStore(t)
	var active, peak atomic.Int32
	eng := NewEngine(s, 2)
	eng.PollInterval = 5 * time.Millisecond
	_ = eng.Register("index", func(ctx context.Context, j Job) error {
		n := active.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		select {
		case <-time.After(40 * time.Millisecond):
		case <-ctx.Done():
		}
		active.Add(-1)
		return nil
	})
	for i := 0; i < 5; i++ {
		_ = i
		k := fmtInt(i)
		_, _, err := s.Enqueue(ctx, "index", "wt:conc:"+k, `{}`, time.Time{})
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { c, cc := context.WithTimeout(context.Background(), 2*time.Second); defer cc(); _ = eng.Stop(c) }()
	deadline := time.Now().Add(3 * time.Second)
	for {
		list, _ := s.List(ctx, 100)
		done := 0
		for _, j := range list {
			if j.State == "succeeded" {
				done++
			}
		}
		if done == 5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("only %d/5 jobs completed", done)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if peak.Load() > 2 {
		t.Fatalf("peak concurrency %d > 2", peak.Load())
	}
}

func fmtInt(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte(48 + i%10)
		i /= 10
	}
	return string(b[p:])
}

func TestWorkerPauseWinsOverHandlerReturningSuccess(t *testing.T) {
	ctx := context.Background()
	s := engineTestStore(t)
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	eng := NewEngine(s, 1)
	eng.PollInterval = 5 * time.Millisecond
	if err := eng.Register("review", func(ctx context.Context, j Job) error {
		if calls.Add(1) == 1 {
			close(started)
			<-release
		}
		return nil // ignores cancellation intentionally: paused must still win over success
	}); err != nil {
		t.Fatal(err)
	}
	id, _, err := s.Enqueue(ctx, "review", "wt:pause-vs-success", `{}`, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = eng.Stop(c)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not start")
	}
	if err := eng.PauseJob(ctx, id); err != nil {
		t.Fatalf("pause running: %v", err)
	}
	close(release)
	p := waitJobState(t, s, id, "paused", 2*time.Second)
	if !p.Paused || p.Attempts != 0 {
		t.Fatalf("pause lost to success: %+v", p)
	}
	if err := eng.ResumeJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	waitJobState(t, s, id, "succeeded", 2*time.Second)
	if calls.Load() != 2 {
		t.Fatalf("calls=%d want 2", calls.Load())
	}
}
