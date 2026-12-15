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

// TestLiveSiliconFlowBGEM3Probe is opt-in and reads the SiliconFlow key only from
// VIRALMIND_LIVE_SF_KEY_FILE; it never prints the credential.
func TestLiveSiliconFlowBGEM3Probe(t *testing.T) {
	p := strings.TrimSpace(os.Getenv("VIRALMIND_LIVE_SF_KEY_FILE")); if p == "" { t.Skip("live test opt-in: set VIRALMIND_LIVE_SF_KEY_FILE") }
	b, err := os.ReadFile(p); if err != nil { t.Fatal("read key file: "+err.Error()) }; key := strings.TrimSpace(string(b)); if key == "" { t.Fatal("empty key file") }
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute); defer cancel()
	paths, err := platform.ResolvePaths(filepath.Join(t.TempDir(), "data")); if err != nil { t.Fatal(err) }
	db, err := sqlite.Open(ctx, paths.DBFile); if err != nil { t.Fatal(err) }; defer db.Close(); if _, err := db.Migrate(ctx, paths.Backups); err != nil { t.Fatal(err) }
	creds, err := credentials.NewDPAPIStore(paths.Credentials); if err != nil { t.Fatal(err) }
	svc := model.NewService(db, creds)
	in := domain.ModelProfileInput{DisplayName:"SiliconFlow BGE-M3 实测", Protocol:"openai", BaseURL:"https://api.siliconflow.cn/v1", Model:"BAAI/bge-m3", APIKey:key}
	prof, err := svc.Save(ctx, in); if err != nil { t.Fatalf("save embedding profile: %v", err) }; defer func(){ _ = svc.Delete(context.Background(), prof.ID) }()
	rep, err := svc.Verify(ctx, prof.ID); if err != nil { t.Fatalf("verify: %v", err) }
	for _, c := range rep.Checks { t.Logf("CHECK %s status=%s latencyMs=%d detail=%s", c.Key, c.Status, c.LatencyMs, c.Detail) }
	t.Logf("EMBED_REPORT ok=%v errorCode=%s errorMessage=%s capabilities=%+v dimension=%d", rep.OK, rep.ErrorCode, rep.ErrorMessage, rep.Capabilities, rep.Dimension)
	if !rep.OK || !rep.Capabilities.Embedding || rep.Dimension <= 0 { t.Fatalf("BGE-M3 embedding probe failed: %+v", rep) }
	if err := svc.Assign(ctx, domain.RoleEmbedding, prof.ID); err != nil { t.Fatalf("assign embedding role: %v", err) }
	got, err := svc.Get(ctx, prof.ID); if err != nil { t.Fatal(err) }
	jb, _ := json.Marshal(got); if strings.Contains(string(jb), key) { t.Fatal("credential leaked in profile JSON") }
	t.Logf("EMBED_PROFILE dimension=%d capabilities=%+v verifiedAt=%s credentialMask=%s", got.Dimension, got.Capabilities, got.VerifiedAt, got.CredentialMask)
}
