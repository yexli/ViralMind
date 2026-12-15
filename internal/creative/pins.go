package creative

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"viralmind/internal/domain"
)

// GetPins returns session-level manual references captured with their current revision.
func (s *Service) GetPins(ctx context.Context, sessionID string) ([]domain.SessionPinView, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT source_type,source_id,revision,title_snapshot FROM session_pins WHERE session_id=? ORDER BY created_at,rowid`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.SessionPinView{}
	for rows.Next() {
		var p domain.SessionPinView
		if err := rows.Scan(&p.SourceKind, &p.SourceID, &p.Revision, &p.Title); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SetPins replaces the session reference list. Every reference is captured with
// its current revision; stale/missing sources and out-of-dictionary kinds are rejected.
func (s *Service) SetPins(ctx context.Context, sessionID string, inputs []domain.PinInput) ([]domain.SessionPinView, error) {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM sessions WHERE id=?`, sessionID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, domain.Err(domain.CodeNotFound, "会话不存在。")
	}
	if len(inputs) > 6 {
		return nil, domain.Err(domain.CodeInvalid, "指定参考最多 6 条。")
	}
	seen := map[string]bool{}
	views := []domain.SessionPinView{}
	for _, in := range inputs {
		kind := strings.ToLower(strings.TrimSpace(in.SourceKind))
		id := strings.TrimSpace(in.SourceID)
		if kind != "case" && kind != "wiki" {
			return nil, domain.Err(domain.CodeInvalid, "指定参考类型无效。")
		}
		if id == "" {
			return nil, domain.Err(domain.CodeInvalid, "指定参考 ID 不能为空。")
		}
		key := kind + "|" + id
		if seen[key] {
			continue
		}
		seen[key] = true
		var v domain.SessionPinView
		v.SourceKind = kind
		v.SourceID = id
		var err error
		if kind == "case" {
			err = s.db.QueryRowContext(ctx, `SELECT c.current_revision,r.title FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision WHERE c.id=? AND c.deleted_at IS NULL`, id).Scan(&v.Revision, &v.Title)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, domain.Err(domain.CodeConflict, "指定案例不存在、已删除或没有当前版本。")
			}
		} else {
			err = s.db.QueryRowContext(ctx, `SELECT current_revision,title FROM wiki_pages WHERE id=? AND state='ready'`, id).Scan(&v.Revision, &v.Title)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, domain.Err(domain.CodeConflict, "指定经验不存在、已失效或已归档。")
			}
		}
		if err != nil {
			return nil, err
		}
		views = append(views, v)
	}
	now := chatNow()
	err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM session_pins WHERE session_id=?`, sessionID); err != nil {
			return err
		}
		for _, v := range views {
			if _, err := tx.ExecContext(ctx, `INSERT INTO session_pins(session_id,source_type,source_id,revision,title_snapshot,created_at) VALUES(?,?,?,?,?,?)`, sessionID, v.SourceKind, v.SourceID, v.Revision, v.Title, now); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE sessions SET updated_at=? WHERE id=?`, now, sessionID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return views, nil
}
