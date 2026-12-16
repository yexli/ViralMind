package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/backup"
	"viralmind/internal/creative"
	"viralmind/internal/domain"
	"viralmind/internal/knowledge"
	"viralmind/internal/model"
	"viralmind/internal/platform"
	"viralmind/internal/platform/credentials"
	"viralmind/internal/platform/logging"
	"viralmind/internal/product"
	"viralmind/internal/retrieval"
	"viralmind/internal/settings"
	"viralmind/internal/store/sqlite"
	"viralmind/internal/tasks"
	"viralmind/internal/wiki"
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
	Products          *product.Service
	Cases             *knowledge.CaseService
	Search            *retrieval.SearchService
	Vectors           *retrieval.VectorService
	Models            *model.Service
	Settings          *settings.Service
	Studio            *creative.Service
	Analysis          *wiki.AnalysisService
	Wiki              *wiki.Service
	Reviews           *wiki.ReviewService
	Instance          *platform.InstanceLock
	MigrationsApplied int
	SchemaVersion     int
	OwnerID           string

	closeOnce sync.Once
	closeErr  error
}

func ownerID() string {
	h, _ := os.Hostname()
	if h == "" {
		h = "windows"
	}
	return fmt.Sprintf("%s:%d:%s", h, os.Getpid(), uuid.NewString())
}

func Open(ctx context.Context, opts Options) (*Runtime, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var lock *platform.InstanceLock
	if opts.AcquireLock {
		var err error
		lock, err = platform.AcquireInstanceLock(opts.InstanceName)
		if err != nil {
			return nil, err
		}
	}
	fail := func(err error) (*Runtime, error) {
		if lock != nil {
			lock.Release()
		}
		return nil, err
	}
	paths, err := platform.ResolvePaths(opts.DataDir)
	if err != nil {
		return fail(err)
	}
	maxSchema, err := sqlite.LatestSchemaVersion()
	if err != nil {
		return fail(err)
	}
	restoredOnStart, err := backup.ApplyPendingRestore(ctx, paths, maxSchema)
	if err != nil {
		return fail(fmt.Errorf("apply pending restore: %w", err))
	}
	logger, closer, err := logging.New(paths.Logs)
	if err != nil {
		return fail(err)
	}
	cleanupLogger := func() {
		if closer != nil {
			_ = closer.Close()
		}
	}
	if restoredOnStart {
		logger.Info("backup.restore_applied_on_startup")
	}
	db, err := sqlite.Open(ctx, paths.DBFile)
	if err != nil {
		cleanupLogger()
		return fail(err)
	}
	cleanupDB := func() { _ = db.Close() }
	n, err := db.Migrate(ctx, paths.Backups)
	if err != nil {
		cleanupDB()
		cleanupLogger()
		return fail(err)
	}
	schema, err := db.SchemaVersion(ctx)
	if err != nil {
		cleanupDB()
		cleanupLogger()
		return fail(err)
	}
	creds, err := credentials.NewDPAPIStore(paths.Credentials)
	if err != nil {
		cleanupDB()
		cleanupLogger()
		return fail(err)
	}
	owner := ownerID()
	store := tasks.NewStore(db, owner)
	if _, err := store.RecoverOnStartup(ctx); err != nil {
		cleanupDB()
		cleanupLogger()
		return fail(err)
	}
	engine := tasks.NewEngine(store, 2)
	engine.Logf = func(format string, args ...any) { logger.Warn(fmt.Sprintf(format, args...), "component", "tasks") }
	logger.Info("app.ready", "version", Version, "schemaVersion", schema, "migrationsApplied", n)
	products := product.NewService(db, paths)
	cases := knowledge.NewCaseService(db)
	settingsSvc := settings.NewService(db)
	modelSvc := model.NewService(db, creds)
	vectorSvc := retrieval.NewVectorService(db, modelSvc)
	searchSvc := retrieval.NewSearchService(db)
	searchSvc.Models = modelSvc
	searchSvc.Vectors = vectorSvc
	studioSvc := creative.NewService(db, products, searchSvc, modelSvc)
	analysisSvc := wiki.NewAnalysisService(db, modelSvc)
	wikiSvc := wiki.NewService(db, modelSvc, searchSvc)
	reviewSvc := wiki.NewReviewService(db, analysisSvc, modelSvc, store)
	reviewSvc.SetTaskWorker(engine)
	if interrupted, recErr := studioSvc.RecoverInterrupted(ctx); recErr != nil {
		cleanupDB()
		cleanupLogger()
		return fail(fmt.Errorf("recover interrupted turns: %w", recErr))
	} else if interrupted > 0 {
		logger.Info("studio.interrupted_recovered", "turns", interrupted)
	}
	if indexed, indexErr := retrieval.EnsureCaseIndex(ctx, db); indexErr != nil {
		cleanupDB()
		cleanupLogger()
		return fail(fmt.Errorf("ensure search index: %w", indexErr))
	} else if indexed > 0 {
		logger.Info("search.index_backfilled", "cases", indexed)
	}
	if err := engine.Register("rebuild", func(jobCtx context.Context, job tasks.Job) error {
		var payload struct {
			Type         string `json:"type"`
			GenerationID string `json:"generationId"`
		}
		if err := json.Unmarshal([]byte(job.PayloadJSON), &payload); err != nil {
			return &tasks.TaskError{Cause: err, Retryable: false}
		}
		if payload.Type != "embedding" || payload.GenerationID == "" {
			return &tasks.TaskError{Cause: fmt.Errorf("unsupported rebuild payload"), Retryable: false}
		}
		err := vectorSvc.BuildGeneration(jobCtx, payload.GenerationID)
		if err == nil {
			return nil
		}
		retry, after, pause := model.RetryAdvice(err)
		var ae *domain.AppError
		if errors.As(err, &ae) && (ae.Code == "EMBEDDING_DIMENSION_MISMATCH" || ae.Code == "BAD_EMBEDDING" || ae.Code == domain.CodeInvalid) {
			retry = false
			pause = ""
		}
		if !retry && pause == "" && jobCtx.Err() == nil {
			_ = vectorSvc.MarkGenerationFailed(context.Background(), payload.GenerationID, err.Error())
		}
		return &tasks.TaskError{Cause: err, Retryable: retry, RetryAfter: after, PauseReason: pause}
	}); err != nil {
		cleanupDB()
		cleanupLogger()
		return fail(fmt.Errorf("register vector worker: %w", err))
	}
	if err := engine.Register("analyze", func(jobCtx context.Context, job tasks.Job) error { return analysisSvc.HandleJob(jobCtx, job) }); err != nil {
		cleanupDB()
		cleanupLogger()
		return fail(fmt.Errorf("register analysis worker: %w", err))
	}
	if err := engine.Register("wiki_merge", func(jobCtx context.Context, job tasks.Job) error { return wikiSvc.HandleMergeJob(jobCtx, job) }); err != nil {
		cleanupDB()
		cleanupLogger()
		return fail(fmt.Errorf("register wiki worker: %w", err))
	}
	if err := engine.Register("review", func(jobCtx context.Context, job tasks.Job) error { return reviewSvc.HandleReviewJob(jobCtx, job) }); err != nil {
		cleanupDB()
		cleanupLogger()
		return fail(fmt.Errorf("register review worker: %w", err))
	}
	return &Runtime{Paths: paths, DB: db, Credentials: creds, Logger: logger, LogCloser: closer, Tasks: store, Worker: engine, Products: products, Cases: cases, Search: searchSvc, Vectors: vectorSvc, Models: modelSvc, Settings: settingsSvc, Studio: studioSvc, Analysis: analysisSvc, Wiki: wikiSvc, Reviews: reviewSvc, Instance: lock, MigrationsApplied: n, SchemaVersion: schema, OwnerID: owner}, nil
}

func (r *Runtime) Start(ctx context.Context) error { return r.Worker.Start(ctx) }

// Close is idempotent. Order: stop worker and flush checkpoints, close DB, close
// log, then release the single-instance mutex.
func (r *Runtime) Close(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	r.closeOnce.Do(func() {
		var errs []error
		if r.Studio != nil {
			if err := r.Studio.Close(ctx); err != nil {
				errs = append(errs, fmt.Errorf("stop studio: %w", err))
			}
		}
		if r.Worker != nil {
			if err := r.Worker.Stop(ctx); err != nil {
				errs = append(errs, fmt.Errorf("stop worker: %w", err))
			}
		}
		if r.DB != nil {
			if err := r.DB.Close(); err != nil {
				errs = append(errs, fmt.Errorf("close db: %w", err))
			}
		}
		if r.Logger != nil {
			r.Logger.Info("app.closed")
		}
		if r.LogCloser != nil {
			if err := r.LogCloser.Close(); err != nil {
				errs = append(errs, fmt.Errorf("close log: %w", err))
			}
		}
		if r.Instance != nil {
			r.Instance.Release()
		}
		r.closeErr = errors.Join(errs...)
	})
	return r.closeErr
}

func (r *Runtime) CloseWithTimeout(d time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	return r.Close(ctx)
}
