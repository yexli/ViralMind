package retrieval

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/domain"
	"viralmind/internal/model"
	"viralmind/internal/store/sqlite"
)

type VectorService struct {
	db      *sqlite.DB
	models  *model.Service
	buildMu sync.Mutex
}

func NewVectorService(db *sqlite.DB, models *model.Service) *VectorService {
	return &VectorService{db: db, models: models}
}

func vectorNow() string { return time.Now().UTC().Format(time.RFC3339Nano) }

const generationCols = `id,profile_id,provider,model,dimension,config_fingerprint,state,error,created_at,updated_at`

func scanGeneration(sc interface{ Scan(...any) error }) (domain.EmbeddingGeneration, error) {
	var g domain.EmbeddingGeneration
	err := sc.Scan(&g.ID, &g.ProfileID, &g.Provider, &g.Model, &g.Dimension, &g.ConfigFingerprint, &g.State, &g.Error, &g.CreatedAt, &g.UpdatedAt)
	return g, err
}

func (v *VectorService) GetGeneration(ctx context.Context, id string) (domain.EmbeddingGeneration, error) {
	g, err := scanGeneration(v.db.QueryRowContext(ctx, `SELECT `+generationCols+` FROM embedding_generations WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return g, domain.Err(domain.CodeNotFound, "向量索引代际不存在。")
	}
	return g, err
}

func (v *VectorService) ActiveGeneration(ctx context.Context) (*domain.EmbeddingGeneration, error) {
	g, err := scanGeneration(v.db.QueryRowContext(ctx, `SELECT `+generationCols+` FROM embedding_generations WHERE state='active' LIMIT 1`))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (v *VectorService) ListGenerations(ctx context.Context) ([]domain.EmbeddingGeneration, error) {
	rows, err := v.db.QueryContext(ctx, `SELECT `+generationCols+` FROM embedding_generations ORDER BY created_at DESC LIMIT 80`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.EmbeddingGeneration{}
	for rows.Next() {
		g, err := scanGeneration(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (v *VectorService) BuildingGenerations(ctx context.Context) ([]domain.EmbeddingGeneration, error) {
	rows, err := v.db.QueryContext(ctx, `SELECT `+generationCols+` FROM embedding_generations WHERE state='building' ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.EmbeddingGeneration{}
	for rows.Next() {
		g, err := scanGeneration(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// CreatePendingGeneration creates (or reuses) a building generation only from a
// verified embedding-capable profile. It never switches the active generation.
func (v *VectorService) CreatePendingGeneration(ctx context.Context, profileID string) (domain.EmbeddingGeneration, error) {
	p, err := v.models.Get(ctx, profileID)
	if err != nil {
		return domain.EmbeddingGeneration{}, err
	}
	if p.VerifiedAt == "" || !p.Capabilities.Embedding || p.Dimension <= 0 {
		return domain.EmbeddingGeneration{}, domain.Err(domain.CodeInvalid, "该模型尚未通过向量化能力检测，不能建立向量索引。")
	}
	if g, err := scanGeneration(v.db.QueryRowContext(ctx, `SELECT `+generationCols+` FROM embedding_generations WHERE state='active' AND config_fingerprint=? AND dimension=? LIMIT 1`, p.ConfigFingerprint, p.Dimension)); err == nil {
		return g, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return domain.EmbeddingGeneration{}, err
	}
	if g, err := scanGeneration(v.db.QueryRowContext(ctx, `SELECT `+generationCols+` FROM embedding_generations WHERE state='building' AND profile_id=? AND config_fingerprint=? AND dimension=? ORDER BY created_at LIMIT 1`, p.ID, p.ConfigFingerprint, p.Dimension)); err == nil {
		return g, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return domain.EmbeddingGeneration{}, err
	}
	g := domain.EmbeddingGeneration{ID: uuid.NewString(), ProfileID: p.ID, Provider: p.DisplayName, Model: p.Model, Dimension: p.Dimension, ConfigFingerprint: p.ConfigFingerprint, State: "building", CreatedAt: vectorNow(), UpdatedAt: vectorNow()}
	err = v.db.WithWrite(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO embedding_generations(id,profile_id,provider,model,dimension,config_fingerprint,state,error,created_at,updated_at) VALUES(?,?,?,?,?,?,'building','',?,?)`, g.ID, g.ProfileID, g.Provider, g.Model, g.Dimension, g.ConfigFingerprint, g.CreatedAt, g.UpdatedAt)
		return err
	})
	if err != nil {
		return domain.EmbeddingGeneration{}, err
	}
	return g, nil
}

// EmbeddingInput is the exact text we send to an embedding model for a chunk.
// It includes title and tags so semantic search can use those signals.
func embeddingInput(title, productName string, productTags, caseTags []string, chunkText string) string {
	parts := []string{title, productName, strings.Join(productTags, " "), strings.Join(caseTags, " "), chunkText}
	return strings.Join(parts, "\n")
}

type chunkForEmbedding struct {
	ID, Text, Title, ProductID, ProductName string
	Revision                                int
	Kind                                    string
}

// eligibleChunkJoins selects exactly the chunks vector build is responsible for:
// current live case revisions plus current ready Wiki revisions. Stale/archived
// Wiki chunks, deleted cases and orphan chunks are excluded from both build and
// the activation coverage denominator.
const eligibleChunkJoins = ` FROM chunks ch LEFT JOIN cases cs ON cs.id=ch.case_id AND cs.deleted_at IS NULL AND cs.current_revision=ch.case_revision LEFT JOIN case_revisions cr ON cr.case_id=ch.case_id AND cr.revision=ch.case_revision LEFT JOIN products p ON p.id=cs.product_id AND p.deleted_at IS NULL LEFT JOIN wiki_pages wp ON wp.id=ch.wiki_id AND wp.current_revision=ch.wiki_revision AND wp.state='ready' LEFT JOIN wiki_revisions wr ON wr.wiki_id=ch.wiki_id AND wr.revision=ch.wiki_revision WHERE (ch.case_id IS NOT NULL AND cs.id IS NOT NULL) OR (ch.wiki_id IS NOT NULL AND wp.id IS NOT NULL)`

func (v *VectorService) currentChunksForEmbedding(ctx context.Context) ([]chunkForEmbedding, error) {
	rows, err := v.db.QueryContext(ctx, `SELECT ch.id,ch.text,CASE WHEN ch.case_id IS NOT NULL THEN COALESCE(cr.title,'') ELSE COALESCE(wr.title,'') END,COALESCE(cs.product_id,''),COALESCE(p.name,''),COALESCE(ch.case_revision,ch.wiki_revision),CASE WHEN ch.case_id IS NOT NULL THEN 'case' ELSE 'wiki' END`+eligibleChunkJoins+` ORDER BY COALESCE(ch.case_id,ch.wiki_id),ch.ordinal`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []chunkForEmbedding
	for rows.Next() {
		var c chunkForEmbedding
		if err := rows.Scan(&c.ID, &c.Text, &c.Title, &c.ProductID, &c.ProductName, &c.Revision, &c.Kind); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func encodeVector(vec []float32) ([]byte, float64) {
	b := make([]byte, len(vec)*4)
	var sum float64
	for i, x := range vec {
		binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(x))
		sum += float64(x) * float64(x)
	}
	return b, math.Sqrt(sum)
}

func decodeVector(b []byte) ([]float32, error) {
	if len(b)%4 != 0 {
		return nil, errors.New("vector byte length not a multiple of 4")
	}
	out := make([]float32, len(b)/4)
	for i := range out {
		x := math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return nil, errors.New("vector contains non-finite float")
		}
		out[i] = x
	}
	return out, nil
}

// BuildGeneration embeds all current active case chunks in bounded batches. It is
// idempotent: existing valid rows for this generation are skipped, so a crash or
// cancellation can resume. The active generation is never modified here.
func (v *VectorService) BuildGeneration(ctx context.Context, id string) error {
	v.buildMu.Lock()
	defer v.buildMu.Unlock()
	g, err := v.GetGeneration(ctx, id)
	if err != nil {
		return err
	}
	if g.State == "retired" || g.State == "failed" {
		return domain.Err(domain.CodeInvalid, "该向量代际已不可构建。")
	}
	if g.State == "active" {
		return nil
	}
	p, key, err := v.models.ResolveByID(ctx, g.ProfileID)
	if err != nil {
		return err
	}
	if p.ConfigFingerprint != g.ConfigFingerprint || p.Dimension != g.Dimension || !p.Capabilities.Embedding {
		return domain.Err(domain.CodeInvalid, "向量模型配置与索引代际不一致，拒绝构建。")
	}
	chunks, err := v.currentChunksForEmbedding(ctx)
	if err != nil {
		return err
	}
	if len(chunks) == 0 {
		return v.ActivateGeneration(ctx, id)
	}

	// Remove embeddings for chunks that no longer exist, and skip valid existing rows.
	validExisting := map[string]bool{}
	rows, err := v.db.QueryContext(ctx, `SELECT e.chunk_id,length(e.vector),e.norm FROM embeddings e JOIN chunks ch ON ch.id=e.chunk_id WHERE e.generation_id=?`, id)
	if err != nil {
		return err
	}
	for rows.Next() {
		var cid string
		var length int
		var norm float64
		if err := rows.Scan(&cid, &length, &norm); err != nil {
			rows.Close()
			return err
		}
		if length == g.Dimension*4 && norm > 0 && !math.IsNaN(norm) {
			validExisting[cid] = true
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	_ = v.db.WithWrite(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM embeddings WHERE generation_id=? AND chunk_id NOT IN (SELECT id FROM chunks)`, id)
		return err
	})

	type todo struct {
		ch    chunkForEmbedding
		input string
	}
	var work []todo
	tagCache := map[string][]string{}
	productTagCache := map[string][]string{}
	for _, ch := range chunks {
		if validExisting[ch.ID] {
			continue
		}
		ct, ok := tagCache[ch.ProductID+ch.Title]
		if !ok {
			_ = ct
		}
		// Tags are cached by source case via a lightweight query below.
		work = append(work, todo{ch: ch})
	}
	_ = productTagCache
	// Build inputs in a second pass with explicit queries (tags are few).
	for i := range work {
		ch := work[i].ch
		if ch.Kind == "wiki" {
			work[i].input = embeddingInput(ch.Title, "", nil, nil, ch.Text)
			continue
		}
		var ct []string
		cr, err := v.db.QueryContext(ctx, `SELECT t.display_name FROM case_revision_tags crt JOIN tags t ON t.id=crt.tag_id WHERE crt.case_id=(SELECT case_id FROM chunks WHERE id=?) AND crt.revision=? ORDER BY t.normalized_name`, ch.ID, ch.Revision)
		if err != nil {
			return err
		}
		for cr.Next() {
			var s string
			if err := cr.Scan(&s); err != nil {
				cr.Close()
				return err
			}
			ct = append(ct, s)
		}
		cr.Close()
		pt, err := loadProductTags(ctx, v.db, ch.ProductID)
		if err != nil {
			return err
		}
		pn := make([]string, 0, len(pt))
		for _, t := range pt {
			pn = append(pn, t.Name)
		}
		work[i].input = embeddingInput(ch.Title, ch.ProductName, pn, ct, ch.Text)
	}
	if len(work) == 0 {
		return v.ActivateGeneration(ctx, id)
	}
	client := model.NewClient(p.BaseURL, key, p.Model)
	const batchSize = 16
	for start := 0; start < len(work); start += batchSize {
		if err := ctx.Err(); err != nil {
			return err
		}
		end := start + batchSize
		if end > len(work) {
			end = len(work)
		}
		batch := work[start:end]
		texts := make([]string, len(batch))
		for i, w := range batch {
			texts[i] = w.input
		}
		vecs, err := client.Embed(ctx, texts)
		if err != nil {
			return err
		}
		if len(vecs) != len(batch) {
			return domain.Err("BAD_EMBEDDING", "嵌入返回数量与批次不一致。")
		}
		now := vectorNow()
		err = v.db.WithWrite(ctx, func(tx *sql.Tx) error {
			for i, vec := range vecs {
				if len(vec) != g.Dimension {
					return domain.Err("EMBEDDING_DIMENSION_MISMATCH", fmt.Sprintf("向量维度为 %d，期望 %d；索引未切换。", len(vec), g.Dimension))
				}
				blob, norm := encodeVector(vec)
				if norm == 0 || math.IsNaN(norm) || math.IsInf(norm, 0) {
					return domain.Err("BAD_EMBEDDING", "嵌入模型返回了零向量或非法数值。")
				}
				if _, err := tx.ExecContext(ctx, `INSERT INTO embeddings(chunk_id,generation_id,vector,norm,created_at) VALUES(?,?,?,?,?) ON CONFLICT(chunk_id,generation_id) DO UPDATE SET vector=excluded.vector,norm=excluded.norm,created_at=excluded.created_at`, batch[i].ch.ID, id, blob, norm, now); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	_ = tagCache
	return v.ActivateGeneration(ctx, id)
}

// ActivateGeneration validates complete, dimension-correct coverage for the
// generation, then atomically retires the old generation, activates this one,
// and assigns its embedding profile to the role.
func (v *VectorService) ActivateGeneration(ctx context.Context, id string) error {
	g, err := v.GetGeneration(ctx, id)
	if err != nil {
		return err
	}
	if g.State == "active" {
		return nil
	}
	if g.State != "building" && g.State != "validating" {
		return domain.Err(domain.CodeInvalid, "只有构建中的向量代际可以切换为当前索引。")
	}
	p, err := v.models.Get(ctx, g.ProfileID)
	if err != nil {
		return err
	}
	if p.VerifiedAt == "" || !p.Capabilities.Embedding || p.ConfigFingerprint != g.ConfigFingerprint || p.Dimension != g.Dimension {
		return domain.Err(domain.CodeInvalid, "目标向量模型配置已变化，需重新检测后再重建。")
	}
	err = v.db.WithWrite(ctx, func(tx *sql.Tx) error {
		var total int
		if err := tx.QueryRowContext(ctx, `SELECT count(*)`+eligibleChunkJoins).Scan(&total); err != nil {
			return err
		}
		if total == 0 {
			return domain.Err("EMPTY_INDEX", "当前没有可向量化的有效分块。")
		}
		var good int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM embeddings e WHERE e.generation_id=? AND length(e.vector)=? AND e.norm>0 AND e.chunk_id IN (SELECT ch.id`+eligibleChunkJoins+`)`, id, g.Dimension*4).Scan(&good); err != nil {
			return err
		}
		if good != total {
			return domain.Err("INCOMPLETE_INDEX", fmt.Sprintf("向量索引不完整（%d/%d），未切换。", good, total))
		}
		if _, err := tx.ExecContext(ctx, `UPDATE embedding_generations SET state='retired',updated_at=? WHERE state='active' AND id<>?`, vectorNow(), id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE embedding_generations SET state='active',error='',updated_at=? WHERE id=?`, vectorNow(), id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO model_assignments(role,profile_id,updated_at) VALUES('embedding',?,?) ON CONFLICT(role) DO UPDATE SET profile_id=excluded.profile_id,updated_at=excluded.updated_at`, g.ProfileID, vectorNow()); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return ae
		}
		return fmt.Errorf("activate embedding generation: %w", err)
	}
	return nil
}

func (v *VectorService) MarkGenerationFailed(ctx context.Context, id, errText string) error {
	errText = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(errText, "\r", " "), "\n", " "))
	if len([]rune(errText)) > 500 {
		errText = string([]rune(errText)[:500])
	}
	_, err := v.db.ExecContext(ctx, `UPDATE embedding_generations SET state='failed',error=?,updated_at=? WHERE id=? AND state IN ('building','validating')`, errText, vectorNow(), id)
	return err
}

// SwitchToProfile implements the safe embedding-model switch. It only assigns the
// new profile immediately when an active generation with the same fingerprint
// already exists; otherwise it starts a building generation and caller enqueues
// the rebuild job. Until activation, the old active generation stays intact.
func (v *VectorService) SwitchToProfile(ctx context.Context, profileID string) (domain.EmbeddingSwitchResult, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" {
		if err := v.models.Assign(ctx, domain.RoleEmbedding, ""); err != nil {
			return domain.EmbeddingSwitchResult{}, err
		}
		return domain.EmbeddingSwitchResult{Status: "active", Note: "已解绑向量角色，本地关键词检索仍然可用。"}, nil
	}
	p, err := v.models.Get(ctx, profileID)
	if err != nil {
		return domain.EmbeddingSwitchResult{}, err
	}
	if p.VerifiedAt == "" || !p.Capabilities.Embedding || p.Dimension <= 0 {
		return domain.EmbeddingSwitchResult{}, domain.Err(domain.CodeInvalid, "该模型尚未通过向量化能力检测，不能分配向量检索角色。")
	}
	active, err := v.ActiveGeneration(ctx)
	if err != nil {
		return domain.EmbeddingSwitchResult{}, err
	}
	if active != nil && active.ConfigFingerprint == p.ConfigFingerprint && active.Dimension == p.Dimension {
		if err := v.models.Assign(ctx, domain.RoleEmbedding, profileID); err != nil {
			return domain.EmbeddingSwitchResult{}, err
		}
		return domain.EmbeddingSwitchResult{Generation: *active, Status: "active", Note: "已使用现有验证通过的向量索引代际，并切换向量模型。"}, nil
	}
	g, err := v.CreatePendingGeneration(ctx, profileID)
	if err != nil {
		return domain.EmbeddingSwitchResult{}, err
	}
	return domain.EmbeddingSwitchResult{Generation: g, Status: g.State, Note: "新向量索引正在构建；验证完成前旧索引与关键词检索保持可用。"}, nil
}
