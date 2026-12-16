package tasks

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Handler executes one claimed job. Handlers must honour ctx cancellation and
// must not open long database transactions around network operations.
type Handler func(ctx context.Context, job Job) error

// TaskError lets a handler declare whether a failure is retryable, whether a
// server supplied Retry-After, or whether the job must wait for the user.
type TaskError struct {
	Cause       error
	Retryable   bool
	RetryAfter  time.Duration
	PauseReason string
	Supersede   bool
}

func (e *TaskError) Error() string {
	if e == nil {
		return "task failed"
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return "task failed"
}

func (e *TaskError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// Engine is the in-process worker runner. It leases jobs through Store and runs
// a bounded number of handlers concurrently, beating their leases while active.
type Engine struct {
	store        *Store
	limit        int
	PollInterval time.Duration
	Logf         func(format string, args ...any)

	mu       sync.Mutex
	handlers map[string]Handler
	inflight map[string]context.CancelFunc
	lastErr  string

	startOnce sync.Once
	stopOnce  sync.Once
	cancel    context.CancelFunc
	done      chan struct{}
	wake      chan struct{}
	workers   sync.WaitGroup
	started   bool
}

func NewEngine(store *Store, concurrency int) *Engine {
	if concurrency < 1 {
		concurrency = 1
	}
	if concurrency > 8 {
		concurrency = 8
	}
	return &Engine{store: store, limit: concurrency, PollInterval: 400 * time.Millisecond, handlers: map[string]Handler{}, inflight: map[string]context.CancelFunc{}, wake: make(chan struct{}, 1)}
}

func (e *Engine) Register(kind string, h Handler) error {
	if !validKinds[kind] {
		return fmt.Errorf("invalid job kind %q", kind)
	}
	if h == nil {
		return errors.New("nil handler")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.handlers[kind]; ok {
		return fmt.Errorf("handler already registered for %s", kind)
	}
	e.handlers[kind] = h
	return nil
}

func (e *Engine) logf(format string, args ...any) {
	if e.Logf != nil {
		e.Logf(format, args...)
	}
}

func (e *Engine) setErr(s string) { e.mu.Lock(); e.lastErr = s; e.mu.Unlock() }

// LastError returns the last worker-level diagnostic (never secret material).
func (e *Engine) LastError() string { e.mu.Lock(); defer e.mu.Unlock(); return e.lastErr }

// Start launches the worker loop. Call RecoverOnStartup on the Store before
// starting the engine to requeue jobs left by a previous process.
func (e *Engine) Start(parent context.Context) error {
	var err error
	e.startOnce.Do(func() {
		e.mu.Lock()
		if e.started {
			e.mu.Unlock()
			return
		}
		e.started = true
		ctx, cancel := context.WithCancel(parent)
		e.cancel = cancel
		e.done = make(chan struct{})
		e.mu.Unlock()
		go e.loop(ctx)
	})
	return err
}

// Stop stops claiming and cancels active handlers, then waits for settlement.
func (e *Engine) Stop(ctx context.Context) error {
	e.mu.Lock()
	done := e.done
	cancel := e.cancel
	e.mu.Unlock()
	if done == nil {
		return nil
	}
	e.stopOnce.Do(func() {
		if cancel != nil {
			cancel()
		}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (e *Engine) wakeLoop() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) loop(ctx context.Context) {
	defer close(e.done)
	ticker := time.NewTicker(e.PollInterval)
	defer ticker.Stop()
	for {
		e.tick(ctx)
		select {
		case <-ctx.Done():
			e.workers.Wait()
			return
		case <-ticker.C:
		case <-e.wake:
		}
	}
}

func (e *Engine) tick(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	e.mu.Lock()
	kinds := make([]string, 0, len(e.handlers))
	for k := range e.handlers {
		kinds = append(kinds, k)
	}
	free := e.limit - len(e.inflight)
	e.mu.Unlock()
	if len(kinds) == 0 || free <= 0 {
		return
	}
	for i := 0; i < free; i++ {
		if ctx.Err() != nil {
			return
		}
		j, err := e.store.Claim(ctx, kinds)
		if err != nil {
			if ctx.Err() == nil {
				e.setErr("claim: " + err.Error())
				e.logf("task claim failed: %v", err)
			}
			return
		}
		if j == nil {
			return
		}
		e.launch(ctx, j)
	}
}

func (e *Engine) launch(parent context.Context, j *Job) {
	ctx, cancel := context.WithCancel(parent)
	e.mu.Lock()
	e.inflight[j.ID] = cancel
	jobCount := len(e.inflight)
	e.mu.Unlock()
	e.workers.Add(1)
	go e.process(ctx, parent, j, cancel)
	_ = jobCount
}

func (e *Engine) cancelInflight(id string) {
	e.mu.Lock()
	cancel := e.inflight[id]
	e.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// CancelJob requests cancellation and interrupts a running handler. Persisted
// state is settled by the worker (cancelled once the handler returns).
func (e *Engine) CancelJob(ctx context.Context, id string) error {
	if err := e.store.CancelJob(ctx, id); err != nil {
		return err
	}
	e.cancelInflight(id)
	return nil
}

// PauseJob prevents new leases and interrupts an active handler; the worker
// then transitions it to paused. A handler that finishes safely commits.
func (e *Engine) PauseJob(ctx context.Context, id string) error {
	if err := e.store.PauseJob(ctx, id); err != nil {
		return err
	}
	e.cancelInflight(id)
	return nil
}

func (e *Engine) ResumeJob(ctx context.Context, id string) error {
	if err := e.store.ResumeJob(ctx, id); err != nil {
		return err
	}
	e.wakeLoop()
	return nil
}

func (e *Engine) RetryJob(ctx context.Context, id string) error {
	if err := e.store.RetryJob(ctx, id); err != nil {
		return err
	}
	e.wakeLoop()
	return nil
}

func (e *Engine) process(ctx context.Context, parent context.Context, j *Job, cancel context.CancelFunc) {
	defer e.workers.Done()
	defer func() { cancel(); e.mu.Lock(); delete(e.inflight, j.ID); e.mu.Unlock() }()
	e.mu.Lock()
	h := e.handlers[j.Kind]
	e.mu.Unlock()
	if h == nil {
		e.settleFail(j, "no handler registered for "+j.Kind, &TaskError{Retryable: false})
		return
	}

	hbDone := make(chan struct{})
	go func() { e.heartbeat(ctx, j); close(hbDone) }()
	err := h(ctx, *j)
	cancel()
	<-hbDone

	settle, cancelSettle := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelSettle()
	if err == nil {
		cerr := e.store.Complete(settle, j.ID, j.LeaseToken)
		if errors.Is(cerr, ErrCancelRequested) {
			_ = e.store.Fail(settle, j.ID, j.LeaseToken, "已按请求取消", FailOptions{})
		} else if errors.Is(cerr, ErrJobPaused) {
			_ = e.store.Fail(settle, j.ID, j.LeaseToken, "已按请求暂停", FailOptions{})
		} else if cerr != nil && !errors.Is(cerr, ErrLeaseLost) {
			e.setErr("settle: " + cerr.Error())
		}
		return
	}
	if parent.Err() != nil {
		if rerr := e.store.Release(settle, j.ID, j.LeaseToken, "应用关闭，任务等待恢复"); rerr != nil && !errors.Is(rerr, ErrLeaseLost) {
			e.setErr("release: " + rerr.Error())
		}
		return
	}
	var te *TaskError
	if errors.As(err, &te) && te.Supersede {
		if serr := e.store.Supersede(settle, j.ID, j.LeaseToken, err.Error()); serr != nil && !errors.Is(serr, ErrLeaseLost) {
			e.setErr("supersede: " + serr.Error())
		}
		return
	}
	o := FailOptions{Retryable: true}
	if errors.As(err, &te) {
		o.Retryable = te.Retryable
		o.RetryAfter = te.RetryAfter
		o.PauseReason = te.PauseReason
	} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		o.Retryable = false
	}
	if ferr := e.store.Fail(settle, j.ID, j.LeaseToken, err.Error(), o); ferr != nil && !errors.Is(ferr, ErrLeaseLost) {
		e.setErr("fail settle: " + ferr.Error())
	}
}

func (e *Engine) settleFail(j *Job, msg string, te *TaskError) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	o := FailOptions{Retryable: te.Retryable, RetryAfter: te.RetryAfter, PauseReason: te.PauseReason}
	_ = e.store.Fail(ctx, j.ID, j.LeaseToken, msg, o)
}

func (e *Engine) heartbeat(ctx context.Context, j *Job) {
	interval := e.store.LeaseTTL / 3
	if interval > 10*time.Second {
		interval = 10 * time.Second
	}
	if interval < 10*time.Millisecond {
		interval = 10 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := e.store.Heartbeat(ctx, j.ID, j.LeaseToken); err != nil {
				if !errors.Is(err, ErrLeaseLost) {
					e.setErr("heartbeat: " + err.Error())
				}
				e.cancelInflight(j.ID)
				return
			}
		}
	}
}
