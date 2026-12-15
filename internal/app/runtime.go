package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/platform"
	"viralmind/internal/platform/credentials"
	"viralmind/internal/platform/logging"
	"viralmind/internal/store/sqlite"
	"viralmind/internal/tasks"
)

const Version = "1.3.1"

type Options struct {
	DataDir      string // empty means %LOCALAPPDATA%\ViralMind; tests pass a temp dir
	InstanceName string
	AcquireLock  bool
}

// Runtime is the composition root for infrastructure. It owns no UI types.
type Runtime struct {
	Paths             platform.Paths
	DB                *sqlite.DB
	Credentials       *credentials.DPAPIStore
	Logger            *slog.Logger
	LogCloser         io.Closer
	Tasks             *tasks.Store
	Worker            *tasks.Engine
	Instance          *platform.InstanceLock
	MigrationsApplied int
	SchemaVersion     int
	OwnerID           string

	closeOnce sync.Once
	closeErr  error
}

func ownerID() string {
	h, _ := os.Hostname()
	if h == "" { h = "windows" }
	return fmt.Sprintf("%s:%d:%s", h, os.Getpid(), uuid.NewString())
}

func Open(ctx context.Context, opts Options) (*Runtime, error) {
	if ctx == nil { ctx = context.Background() }
	var lock *platform.InstanceLock
	if opts.AcquireLock {
		var err error
		lock, err = platform.AcquireInstanceLock(opts.InstanceName)
		if err != nil { return nil, err }
	}
	fail := func(err error) (*Runtime, error) {
		if lock != nil { lock.Release() }
		return nil, err
	}
	paths, err := platform.ResolvePaths(opts.DataDir)
	if err != nil { return fail(err) }
	logger, closer, err := logging.New(paths.Logs)
	if err != nil { return fail(err) }
	cleanupLogger := func() { if closer != nil { _ = closer.Close() } }
	db, err := sqlite.Open(ctx, paths.DBFile)
	if err != nil { cleanupLogger(); return fail(err) }
	cleanupDB := func() { _ = db.Close() }
	n, err := db.Migrate(ctx, paths.Backups)
	if err != nil { cleanupDB(); cleanupLogger(); return fail(err) }
	schema, err := db.SchemaVersion(ctx)
	if err != nil { cleanupDB(); cleanupLogger(); return fail(err) }
	creds, err := credentials.NewDPAPIStore(paths.Credentials)
	if err != nil { cleanupDB(); cleanupLogger(); return fail(err) }
	owner := ownerID()
	store := tasks.NewStore(db, owner)
	if _, err := store.RecoverOnStartup(ctx); err != nil { cleanupDB(); cleanupLogger(); return fail(err) }
	engine := tasks.NewEngine(store, 2)
	engine.Logf = func(format string, args ...any) { logger.Warn(fmt.Sprintf(format, args...), "component", "tasks") }
	logger.Info("app.ready", "version", Version, "schemaVersion", schema, "migrationsApplied", n)
	return &Runtime{Paths: paths, DB: db, Credentials: creds, Logger: logger, LogCloser: closer, Tasks: store, Worker: engine, Instance: lock, MigrationsApplied: n, SchemaVersion: schema, OwnerID: owner}, nil
}

func (r *Runtime) Start(ctx context.Context) error { return r.Worker.Start(ctx) }

// Close is idempotent. Order: stop worker and flush checkpoints, close DB, close
// log, then release the single-instance mutex.
func (r *Runtime) Close(ctx context.Context) error {
	if ctx == nil { ctx = context.Background() }
	r.closeOnce.Do(func() {
		var errs []error
		if r.Worker != nil { if err := r.Worker.Stop(ctx); err != nil { errs = append(errs, fmt.Errorf("stop worker: %w", err)) } }
		if r.DB != nil { if err := r.DB.Close(); err != nil { errs = append(errs, fmt.Errorf("close db: %w", err)) } }
		if r.Logger != nil { r.Logger.Info("app.closed") }
		if r.LogCloser != nil { if err := r.LogCloser.Close(); err != nil { errs = append(errs, fmt.Errorf("close log: %w", err)) } }
		if r.Instance != nil { r.Instance.Release() }
		r.closeErr = errors.Join(errs...)
	})
	return r.closeErr
}

func (r *Runtime) CloseWithTimeout(d time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	return r.Close(ctx)
}
