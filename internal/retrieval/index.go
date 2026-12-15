package retrieval

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/store/sqlite"
)

type CaseIndexInput struct {
	CaseID    string
	Revision  int
	Title     string
	RawText   string
	Tags      []string
	CreatedAt string
}

func indexNow() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// IndexCaseRevisionTx replaces all searchable chunks for a case inside the
// caller transaction. Old revisions leave the index in the same transaction as
// the new revision pointer, so readers can never observe a mixed revision.
func IndexCaseRevisionTx(ctx context.Context, tx *sql.Tx, in CaseIndexInput) error {
	if strings.TrimSpace(in.CaseID) == "" || in.Revision < 1 {
		return errors.New("invalid case index input")
	}
	if err := removeCaseIndexRowsTx(ctx, tx, in.CaseID); err != nil {
		return err
	}
	chunks := ChunkText(in.RawText)
	created := in.CreatedAt
	if created == "" {
		created = indexNow()
	}
	tags := strings.Join(in.Tags, " ")
	for _, ch := range chunks {
		id := uuid.NewString()
		if _, err := tx.ExecContext(ctx, `INSERT INTO chunks(id,case_id,case_revision,ordinal,text,start_rune,end_rune,chunk_hash,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, id, in.CaseID, in.Revision, ch.Ordinal, ch.Text, ch.StartRune, ch.EndRune, ch.Hash, created); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO search_fts(chunk_id,source_kind,source_id,revision,title,body,tags) VALUES(?,?,?,?,?,?,?)`, id, "case", in.CaseID, in.Revision, in.Title, ch.Text, tags)
		if err != nil {
			return err
		}
		rowid, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO search_fts_map(fts_rowid,chunk_id) VALUES(?,?)`, rowid, id); err != nil {
			return err
		}
	}
	return nil
}

func removeCaseIndexRowsTx(ctx context.Context, tx *sql.Tx, caseID string) error {
	rows, err := tx.QueryContext(ctx, `SELECT m.fts_rowid FROM search_fts_map m JOIN chunks c ON c.id=m.chunk_id WHERE c.case_id=?`, caseID)
	if err != nil {
		return err
	}
	var rowids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		rowids = append(rowids, id)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range rowids {
		if _, err := tx.ExecContext(ctx, `DELETE FROM search_fts WHERE rowid=?`, id); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM search_fts_map WHERE chunk_id IN (SELECT id FROM chunks WHERE case_id=?)`, caseID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM chunks WHERE case_id=?`, caseID)
	return err
}

// RemoveCaseIndexTx makes a deleted case immediately unreachable by search.
func RemoveCaseIndexTx(ctx context.Context, tx *sql.Tx, caseID string) error {
	return removeCaseIndexRowsTx(ctx, tx, caseID)
}

type rowsQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func loadCaseTagsForIndex(ctx context.Context, q rowsQueryer, caseID string, revision int) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT t.display_name FROM case_revision_tags crt JOIN tags t ON t.id=crt.tag_id WHERE crt.case_id=? AND crt.revision=? ORDER BY t.normalized_name`, caseID, revision)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		tags = append(tags, s)
	}
	return tags, rows.Err()
}

// ReindexAllCases is the explicit recovery/rebuild path. It clears case chunks
// and the FTS trigram rows, then rebuilds from current, active revisions only.
func ReindexAllCases(ctx context.Context, db *sqlite.DB) (int, error) {
	rows, err := db.QueryContext(ctx, `SELECT c.id,c.current_revision,r.title,r.raw_text,r.created_at FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision WHERE c.deleted_at IS NULL ORDER BY c.created_at`)
	if err != nil {
		return 0, err
	}
	var inputs []CaseIndexInput
	for rows.Next() {
		var in CaseIndexInput
		if err := rows.Scan(&in.CaseID, &in.Revision, &in.Title, &in.RawText, &in.CreatedAt); err != nil {
			rows.Close()
			return 0, err
		}
		inputs = append(inputs, in)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	for i := range inputs {
		tags, err := loadCaseTagsForIndex(ctx, db, inputs[i].CaseID, inputs[i].Revision)
		if err != nil {
			return 0, err
		}
		inputs[i].Tags = tags
	}
	err = db.WithWrite(ctx, func(tx *sql.Tx) error {
		var rowids []int64
		rs, err := tx.QueryContext(ctx, `SELECT fts_rowid FROM search_fts_map`)
		if err != nil {
			return err
		}
		for rs.Next() {
			var id int64
			if err := rs.Scan(&id); err != nil {
				rs.Close()
				return err
			}
			rowids = append(rowids, id)
		}
		if err := rs.Close(); err != nil {
			return err
		}
		for _, id := range rowids {
			if _, err := tx.ExecContext(ctx, `DELETE FROM search_fts WHERE rowid=?`, id); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM search_fts_map`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM chunks WHERE case_id IS NOT NULL`); err != nil {
			return err
		}
		for _, in := range inputs {
			if err := IndexCaseRevisionTx(ctx, tx, in); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(inputs), nil
}

// EnsureCaseIndex backfills cases created before the FTS migration. It checks a
// cheap missing-chunk condition and only calls the full rebuild when needed.
func EnsureCaseIndex(ctx context.Context, db *sqlite.DB) (int, error) {
	var missing int
	err := db.QueryRowContext(ctx, `SELECT count(*) FROM cases c WHERE c.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM chunks ch WHERE ch.case_id=c.id AND ch.case_revision=c.current_revision)`).Scan(&missing)
	if err != nil {
		return 0, err
	}
	if missing == 0 {
		return 0, nil
	}
	return ReindexAllCases(ctx, db)
}
