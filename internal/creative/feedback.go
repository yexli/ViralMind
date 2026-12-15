package creative

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/domain"
)

func feedbackTime() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func normalizeFeedbackInput(in domain.CreativeFeedbackInput) (domain.CreativeFeedbackInput, error) {
	in.VersionID = strings.TrimSpace(in.VersionID)
	in.Note = strings.TrimSpace(in.Note)
	if in.VersionID == "" {
		return in, domain.Err(domain.CodeInvalid, "必须关联创意版本。")
	}
	if len([]rune(in.Note)) > 1000 {
		return in, domain.Err(domain.CodeInvalid, "备注不能超过 1000 字。")
	}
	if in.PublishedAt != nil {
		s := strings.TrimSpace(*in.PublishedAt)
		if s == "" {
			in.PublishedAt = nil
		} else {
			if _, err := time.Parse("2006-01-02", s); err != nil {
				return in, domain.Err(domain.CodeInvalid, "发布时间格式应为 YYYY-MM-DD，或留空。")
			}
			in.PublishedAt = &s
		}
	}
	if in.Views != nil && (*in.Views < 0 || *in.Views > 1000000000) {
		return in, domain.Err(domain.CodeInvalid, "播放量必须是非负整数，或留空。")
	}
	if in.Transactions != nil && (*in.Transactions < 0 || *in.Transactions > 1000000000) {
		return in, domain.Err(domain.CodeInvalid, "成交数必须是非负整数，或留空。")
	}
	return in, nil
}

// AddFeedback stores manual observation only. NULL remains distinct from zero and
// the table is never read by Wiki, search indexing or creative retrieval.
func (s *Service) AddFeedback(ctx context.Context, in domain.CreativeFeedbackInput) (domain.CreativeFeedback, error) {
	in, err := normalizeFeedbackInput(in)
	if err != nil {
		return domain.CreativeFeedback{}, err
	}
	var vid string
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM creative_versions WHERE id=? AND status='succeeded'`, in.VersionID).Scan(&vid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.CreativeFeedback{}, domain.Err(domain.CodeNotFound, "创意版本不存在或尚未成功。")
		}
		return domain.CreativeFeedback{}, err
	}
	var pub any
	if in.PublishedAt != nil {
		pub = *in.PublishedAt
	}
	var views, tx any
	if in.Views != nil {
		views = *in.Views
	}
	if in.Transactions != nil {
		tx = *in.Transactions
	}
	id := uuid.NewString()
	now := feedbackTime()
	_, err = s.db.ExecContext(ctx, `INSERT INTO creative_feedback(id,version_id,published_at,views,transactions,note,observed_at,created_at) VALUES(?,?,?,?,?,?,?,?)`, id, in.VersionID, pub, views, tx, in.Note, now, now)
	if err != nil {
		return domain.CreativeFeedback{}, err
	}
	return domain.CreativeFeedback{ID: id, VersionID: in.VersionID, PublishedAt: in.PublishedAt, Views: in.Views, Transactions: in.Transactions, Note: in.Note, ObservedAt: now, CreatedAt: now}, nil
}

func (s *Service) ListFeedback(ctx context.Context, versionID string) ([]domain.CreativeFeedback, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,version_id,published_at,views,transactions,note,observed_at,created_at FROM creative_feedback WHERE version_id=? ORDER BY observed_at DESC, rowid DESC`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CreativeFeedback{}
	for rows.Next() {
		var f domain.CreativeFeedback
		var pub sql.NullString
		var views, tx sql.NullInt64
		if err := rows.Scan(&f.ID, &f.VersionID, &pub, &views, &tx, &f.Note, &f.ObservedAt, &f.CreatedAt); err != nil {
			return nil, err
		}
		if pub.Valid {
			s := pub.String
			f.PublishedAt = &s
		}
		if views.Valid {
			v := int(views.Int64)
			f.Views = &v
		}
		if tx.Valid {
			v := int(tx.Int64)
			f.Transactions = &v
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Service) DeleteFeedback(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM creative_feedback WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return domain.Err(domain.CodeNotFound, "反馈记录不存在。")
	}
	return nil
}
