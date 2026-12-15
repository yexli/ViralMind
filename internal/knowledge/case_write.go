package knowledge

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/domain"
	"viralmind/internal/retrieval"
	"viralmind/internal/tasks"
	"viralmind/internal/wiki"
)

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func ensureActiveProductTx(ctx context.Context, tx *sql.Tx, productID string) error {
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM products WHERE id=? AND deleted_at IS NULL`, productID).Scan(&n); err != nil {
		return err
	}
	if n != 1 {
		return domain.Err(domain.CodeInvalid, "关联产品不存在或已删除。")
	}
	return nil
}

func findDuplicateCase(ctx context.Context, q queryer, productID, hash, excludeID string) (string, error) {
	query := `SELECT c.id FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision WHERE c.product_id=? AND c.deleted_at IS NULL AND r.raw_sha256=?`
	args := []any{productID, hash}
	if excludeID != "" {
		query += ` AND c.id<>?`
		args = append(args, excludeID)
	}
	var id string
	err := q.QueryRowContext(ctx, query+` LIMIT 1`, args...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return id, nil
}

func sameTagNames(current []domain.CaseTag, normalized []string) bool {
	if len(current) != len(normalized) {
		return false
	}
	set := map[string]bool{}
	for _, t := range current {
		set[strings.ToLower(strings.Join(strings.Fields(t.Name), " "))] = true
	}
	for _, n := range normalized {
		if !set[n] {
			return false
		}
	}
	return true
}

func ensureTagTx(ctx context.Context, tx *sql.Tx, display, normalized, now string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM tags WHERE normalized_name=?`, normalized).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		id = uuid.NewString()
		if _, err := tx.ExecContext(ctx, `INSERT INTO tags(id,normalized_name,display_name,created_at) VALUES(?,?,?,?)`, id, normalized, display, now); err != nil {
			return "", err
		}
		return id, nil
	}
	return id, err
}

func writeManualCaseTags(ctx context.Context, tx *sql.Tx, caseID string, revision int, displays, normalized []string, now string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM case_revision_tags WHERE case_id=? AND revision=?`, caseID, revision); err != nil {
		return err
	}
	for i, norm := range normalized {
		tagID, err := ensureTagTx(ctx, tx, displays[i], norm, now)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO case_revision_tags(case_id,revision,tag_id,source,created_at) VALUES(?,?,?,'manual',?)`, caseID, revision, tagID, now); err != nil {
			return err
		}
	}
	return nil
}

// enqueueAnalysisIfEnabled adds the durable analyze outbox row in the same
// transaction as the case revision, so source and task can never diverge.
func enqueueAnalysisIfEnabled(ctx context.Context, tx *sql.Tx, caseID string, revision int) error {
	var auto string
	err := tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key='auto.analyze'`).Scan(&auto)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if auto != "1" {
		return nil
	}
	var fp sql.NullString
	_ = tx.QueryRowContext(ctx, `SELECT p.config_fingerprint FROM model_assignments a JOIN model_profiles p ON p.id=a.profile_id WHERE a.role='chat'`).Scan(&fp)
	fingerprint := "none"
	if fp.Valid && strings.TrimSpace(fp.String) != "" {
		fingerprint = fp.String
	}
	payload, _ := json.Marshal(map[string]any{"caseId": caseID, "revision": revision, "templateVersion": domain.CaseAnalysisTemplateVersion})
	key := fmt.Sprintf("analyze:%s:%d:%s:%s", caseID, revision, domain.CaseAnalysisTemplateVersion, fingerprint)
	_, _, err = tasks.EnqueueTx(ctx, tx, "analyze", key, string(payload), time.Now().UTC())
	return err
}

// Save appends a new immutable revision when content, product, tags or source
// fields change. It never overwrites case_revisions. Conflicting concurrent
// revisions fail with a CAS conflict and leave the user text intact.
func (s *CaseService) Save(ctx context.Context, in domain.CaseSaveInput) (domain.CaseDetail, error) {
	c, err := cleanCase(in)
	if err != nil {
		return domain.CaseDetail{}, err
	}
	var outID string
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		if err := ensureActiveProductTx(ctx, tx, c.ProductID); err != nil {
			return err
		}
		now := caseNow()
		if c.ID == "" {
			if !c.ConfirmDuplicate {
				dup, err := findDuplicateCase(ctx, tx, c.ProductID, c.SHA256, "")
				if err != nil {
					return err
				}
				if dup != "" {
					return domain.Err(domain.CodeConflict, "同一产品已存在完全相同的原文。请确认重复后再保存，或修改原文。")
				}
			}
			id := uuid.NewString()
			if _, err := tx.ExecContext(ctx, `INSERT INTO cases(id,product_id,current_revision,created_at,updated_at) VALUES(?,?,1,?,?)`, id, c.ProductID, now, now); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO case_revisions(id,case_id,revision,title,raw_text,raw_sha256,source_url,note,created_at) VALUES(?,?,1,?,?,?,?,?,?)`, uuid.NewString(), id, c.Title, c.RawText, c.SHA256, c.SourceURL, c.Note, now); err != nil {
				return err
			}
			if err := writeManualCaseTags(ctx, tx, id, 1, c.Tags, c.NormalizedTags, now); err != nil {
				return err
			}
			if err := retrieval.IndexCaseRevisionTx(ctx, tx, retrieval.CaseIndexInput{CaseID: id, Revision: 1, Title: c.Title, RawText: c.RawText, Tags: c.Tags, CreatedAt: now}); err != nil {
				return err
			}
			if err := enqueueAnalysisIfEnabled(ctx, tx, id, 1); err != nil {
				return err
			}
			outID = id
			return nil
		}
		old, err := s.getDetail(ctx, tx, c.ID, 0)
		if err != nil {
			return err
		}
		if old.RawSHA256 != c.SHA256 || old.ProductID != c.ProductID {
			if !c.ConfirmDuplicate {
				dup, err := findDuplicateCase(ctx, tx, c.ProductID, c.SHA256, c.ID)
				if err != nil {
					return err
				}
				if dup != "" {
					return domain.Err(domain.CodeConflict, "同一产品已存在完全相同的原文。请确认重复后再保存，或修改原文。")
				}
			}
		}
		if old.ProductID == c.ProductID && old.Title == c.Title && old.RawText == c.RawText && old.SourceURL == c.SourceURL && old.Note == c.Note && sameTagNames(old.Tags, c.NormalizedTags) {
			outID = c.ID
			return nil
		}
		newRev := old.Revision + 1
		if _, err := tx.ExecContext(ctx, `INSERT INTO case_revisions(id,case_id,revision,title,raw_text,raw_sha256,source_url,note,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, uuid.NewString(), c.ID, newRev, c.Title, c.RawText, c.SHA256, c.SourceURL, c.Note, now); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE cases SET product_id=?,current_revision=?,updated_at=? WHERE id=? AND current_revision=? AND deleted_at IS NULL`, c.ProductID, newRev, now, c.ID, old.Revision)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return domain.Err(domain.CodeConflict, "案例已被其他操作更新，请重新载入后再保存。")
		}
		if err := writeManualCaseTags(ctx, tx, c.ID, newRev, c.Tags, c.NormalizedTags, now); err != nil {
			return err
		}
		if err := retrieval.IndexCaseRevisionTx(ctx, tx, retrieval.CaseIndexInput{CaseID: c.ID, Revision: newRev, Title: c.Title, RawText: c.RawText, Tags: c.Tags, CreatedAt: now}); err != nil {
			return err
		}
		if err := enqueueAnalysisIfEnabled(ctx, tx, c.ID, newRev); err != nil {
			return err
		}
		if _, err := wiki.MarkCaseSourcesStaleTx(ctx, tx, c.ID, newRev); err != nil {
			return err
		}
		if err := wiki.MarkReviewCasesStaleTx(ctx, tx, c.ID); err != nil {
			return err
		}
		outID = c.ID
		return nil
	})
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return domain.CaseDetail{}, ae
		}
		return domain.CaseDetail{}, domain.ErrWrap(domain.CodeInternal, "保存案例失败。", err)
	}
	return s.Get(ctx, outID)
}

func (s *CaseService) Delete(ctx context.Context, id string, confirmed bool) error {
	if !confirmed {
		return domain.Err(domain.CodeBlocked, "删除案例前需要明确确认。")
	}
	err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		now := caseNow()
		res, err := tx.ExecContext(ctx, `UPDATE cases SET deleted_at=?,updated_at=? WHERE id=? AND deleted_at IS NULL`, now, now, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return domain.Err(domain.CodeNotFound, "案例不存在或已删除。")
		}
		if err := retrieval.RemoveCaseIndexTx(ctx, tx, id); err != nil {
			return err
		}
		if _, err := wiki.MarkCaseSourcesStaleTx(ctx, tx, id, 0); err != nil {
			return err
		}
		if err := wiki.MarkReviewCasesStaleTx(ctx, tx, id); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return ae
		}
		return domain.ErrWrap(domain.CodeInternal, "删除案例失败。", err)
	}
	return nil
}

// Restore creates a new revision from an older one; it never rewinds history.
func (s *CaseService) Restore(ctx context.Context, id string, revision int) (domain.CaseDetail, error) {
	d, err := s.GetRevision(ctx, id, revision)
	if err != nil {
		return domain.CaseDetail{}, err
	}
	tags := make([]string, 0, len(d.Tags))
	for _, t := range d.Tags {
		tags = append(tags, t.Name)
	}
	// Restoring is an explicit rollback action; confirm duplicates so an earlier
	// revision can still be restored when a later duplicate exists.
	return s.Save(ctx, domain.CaseSaveInput{ID: id, ProductID: d.ProductID, Title: d.Title, RawText: d.RawText, SourceURL: d.SourceURL, Note: d.Note, Tags: tags, ConfirmDuplicate: true})
}
