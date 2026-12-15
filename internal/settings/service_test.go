package settings

import (
	"context"
	"path/filepath"
	"testing"

	"viralmind/internal/domain"
	"viralmind/internal/store/sqlite"
)

func TestSettingsDefaultsRoundTripAndValidation(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	s := NewService(db)
	got, err := s.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultMode != "smart" || got.DefaultScope != "smart" || got.DefaultStrength != "smart" || got.DefaultQuantity != 3 || !got.AutoAnalyze || !got.AutoWiki || got.VisionUploadEnabled {
		t.Fatalf("defaults: %+v", got)
	}
	want := domain.AppSettings{DefaultMode: "quick", DefaultScope: "all", DefaultStrength: "recombine", DefaultQuantity: 2, AutoAnalyze: false, AutoWiki: true, VisionUploadEnabled: true}
	saved, err := s.Save(ctx, want)
	if err != nil {
		t.Fatal(err)
	}
	if saved != want {
		t.Fatalf("saved=%+v want=%+v", saved, want)
	}
	again, err := s.Get(ctx)
	if err != nil || again != want {
		t.Fatalf("reloaded=%+v err=%v", again, err)
	}
	bad := want
	bad.DefaultQuantity = 4
	if _, err := s.Save(ctx, bad); err == nil {
		t.Fatal("quantity 4 accepted")
	}
	bad = want
	bad.DefaultStrength = "wild"
	if _, err := s.Save(ctx, bad); err == nil {
		t.Fatal("invalid strength accepted")
	}
}
