//go:build live_test

package model_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"viralmind/internal/domain"
	"viralmind/internal/model"
	"viralmind/internal/platform"
	"viralmind/internal/platform/credentials"
	"viralmind/internal/store/sqlite"
)

// TestLiveDeepSeekFlashProbe is an explicitly opt-in live test: it reads the key
// from VIRALMIND_LIVE_KEY_FILE, never prints it, and is excluded from normal runs.
func TestLiveDeepSeekFlashProbe(t *testing.T) {
	keyFile := strings.TrimSpace(os.Getenv("VIRALMIND_LIVE_KEY_FILE"))
	if keyFile == "" {
		t.Skip("live test opt-in: set VIRALMIND_LIVE_KEY_FILE")
	}
	b, err := os.ReadFile(keyFile)
	if err != nil {
		t.Fatal("read key file: " + err.Error())
	}
	key := strings.TrimSpace(string(b))
	if key == "" {
		t.Fatal("empty key file")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	paths, err := platform.ResolvePaths(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(ctx, paths.DBFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Migrate(ctx, paths.Backups); err != nil {
		t.Fatal(err)
	}
	creds, err := credentials.NewDPAPIStore(paths.Credentials)
	if err != nil {
		t.Fatal(err)
	}
	svc := model.NewService(db, creds)
	in := domain.ModelProfileInput{DisplayName: "DeepSeek Flash 实测", Protocol: "openai", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-flash", APIKey: key}
	prof, err := svc.Save(ctx, in)
	if err != nil {
		t.Fatalf("save profile: %v", err)
	}
	defer func() { _ = svc.Delete(context.Background(), prof.ID) }()
	rep, err := svc.Verify(ctx, prof.ID)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	for _, c := range rep.Checks {
		t.Logf("CHECK %s status=%s latencyMs=%d detail=%s", c.Key, c.Status, c.LatencyMs, c.Detail)
	}
	t.Logf("REPORT ok=%v errorCode=%s errorMessage=%s capabilities=%+v dimension=%d latencyChecks=%d", rep.OK, rep.ErrorCode, rep.ErrorMessage, rep.Capabilities, rep.Dimension, len(rep.Checks))
	if !rep.OK {
		t.Fatalf("probe not OK: %s %s", rep.ErrorCode, rep.ErrorMessage)
	}
	if !rep.Capabilities.Chat || !rep.Capabilities.Streaming {
		t.Fatalf("required chat/streaming capabilities missing: %+v", rep.Capabilities)
	}
	if err := svc.Assign(ctx, domain.RoleChat, prof.ID); err != nil {
		t.Fatalf("assign chat: %v", err)
	}
	got, err := svc.Get(ctx, prof.ID)
	if err != nil {
		t.Fatal(err)
	}
	jb, _ := json.Marshal(got)
	if strings.Contains(string(jb), key) {
		t.Fatal("credential leaked in model profile JSON")
	}
	if !got.HasCredential || got.CredentialMask == "" {
		t.Fatalf("credential presence not reported: %+v", got)
	}
	t.Logf("PROFILE hasCredential=%v mask=%s capabilities=%+v assigned=%v verifiedAt=%s", got.HasCredential, got.CredentialMask, got.Capabilities, got.AssignedRoles, got.VerifiedAt)
}
