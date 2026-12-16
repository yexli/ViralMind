package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	appPkg "viralmind/internal/app"
	"viralmind/internal/store/sqlite"
	"viralmind/internal/tasks"
)

func waitTaskState(t *testing.T, s *tasks.Store, id, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		j, err := s.Get(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if j.State == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("task state=%s want %s", j.State, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Regression: TaskPause/TaskResume/TaskCancel must go through the Engine so they
// cancel the context of an already-running handler (not merely set flags in Store).
func TestTaskAPIPauseResumeCancelInterruptActiveHandler(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "api-tasks.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	store := tasks.NewStore(db, "api-task-test")
	eng := tasks.NewEngine(store, 1)
	eng.PollInterval = 5 * time.Millisecond
	started := make(chan struct{}, 2)
	if err := eng.Register("analyze", func(ctx context.Context, j tasks.Job) error {
		started <- struct{}{}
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
	app := &App{runtime: &appPkg.Runtime{Tasks: store, Worker: eng}}
	id, _, err := store.Enqueue(ctx, "analyze", "api-task-active", `{}`, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not start")
	}
	if res := app.TaskPause(id); !res.OK {
		t.Fatalf("TaskPause failed: %+v", res.Error)
	}
	waitTaskState(t, store, id, "paused")
	if res := app.TaskResume(id); !res.OK {
		t.Fatalf("TaskResume failed: %+v", res.Error)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("resumed handler did not start")
	}
	if res := app.TaskCancel(id); !res.OK {
		t.Fatalf("TaskCancel failed: %+v", res.Error)
	}
	waitTaskState(t, store, id, "cancelled")
}
