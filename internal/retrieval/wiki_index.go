package retrieval

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/store/sqlite"
)

type WikiIndexInput struct {
	WikiID        string
	Revision      int
	Title         string
	CategoryLabel string
	Method        string
	Conditions    string
	Transfer      string
	Limitations   string
	Tags          []string
	CreatedAt     string
}

func WikiSearchText(in WikiIndexInput) string {
	return "标题：" + in.Title + "\n分类：" + in.CategoryLabel + "\n方法：" + in.Method + "\n适用条件：" + in.Conditions + "\n迁移方法：" + in.Transfer + "\n局限：" + in.Limitations
}

func removeWikiIndexRowsTx(ctx context.Context, tx *sql.Tx, wikiID string) error {
	rows, err := tx.QueryContext(ctx, `SELECT m.fts_rowid FROM search_fts_map m JOIN chunks c ON c.id=m.chunk_id WHERE c.wiki_id=?`, wikiID)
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
	for _, id := range rowids {
		if _, err := tx.ExecContext(ctx, `DELETE FROM search_fts WHERE rowid=?`, id); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM search_fts_map WHERE chunk_id IN (SELECT id FROM chunks WHERE wiki_id=?)`, wikiID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM chunks WHERE wiki_id=?`, wikiID)
	return err
}

// IndexWikiRevisionTx replaces the search index for a wiki page with its current
// ready revision inside the caller transaction. Stale/archived pages are removed.
func IndexWikiRevisionTx(ctx context.Context, tx *sql.Tx, in WikiIndexInput) error {
	if strings.TrimSpace(in.WikiID) == "" || in.Revision < 1 {
		return sql.ErrNoRows
	}
	if err := removeWikiIndexRowsTx(ctx, tx, in.WikiID); err != nil {
		return err
	}
	text := WikiSearchText(in)
	created := in.CreatedAt
	if created == "" {
		created = time.Now().UTC().Format(time.RFC3339Nano)
	}
	tags := strings.Join(in.Tags, " ")
	for _, ch := range ChunkText(text) {
		id := uuid.NewString()
		if _, err := tx.ExecContext(ctx, `INSERT INTO chunks(id,wiki_id,wiki_revision,ordinal,text,start_rune,end_rune,chunk_hash,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, id, in.WikiID, in.Revision, ch.Ordinal, ch.Text, ch.StartRune, ch.EndRune, ch.Hash, created); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO search_fts(chunk_id,source_kind,source_id,revision,title,body,tags) VALUES(?,?,?,?,?,?,?)`, id, "wiki", in.WikiID, in.Revision, in.Title, ch.Text, tags)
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

func RemoveWikiIndexTx(ctx context.Context, tx *sql.Tx, wikiID string) error {
	return removeWikiIndexRowsTx(ctx, tx, wikiID)
}

// ReindexAllWikis removes every wiki chunk/FTS row and re-indexes only ready pages.
func ReindexAllWikis(ctx context.Context, db *sqlite.DB) (int, error) {
	rows, err := db.QueryContext(ctx, `SELECT p.id,p.current_revision,p.title,p.category,r.method,r.conditions,r.transfer,r.limitations,r.created_at FROM wiki_pages p JOIN wiki_revisions r ON r.wiki_id=p.id AND r.revision=p.current_revision WHERE p.state='ready'`)
	if err != nil {
		return 0, err
	}
	var inputs []WikiIndexInput
	for rows.Next() {
		var in WikiIndexInput
		var category string
		if err := rows.Scan(&in.WikiID, &in.Revision, &in.Title, &category, &in.Method, &in.Conditions, &in.Transfer, &in.Limitations, &in.CreatedAt); err != nil {
			rows.Close()
			return 0, err
		}
		in.CategoryLabel = category
		inputs = append(inputs, in)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	err = db.WithWrite(ctx, func(tx *sql.Tx) error {
		var ids []int64
		rs, err := tx.QueryContext(ctx, `SELECT m.fts_rowid FROM search_fts_map m JOIN chunks c ON c.id=m.chunk_id WHERE c.wiki_id IS NOT NULL`)
		if err != nil {
			return err
		}
		for rs.Next() {
			var id int64
			if err := rs.Scan(&id); err != nil {
				rs.Close()
				return err
			}
			ids = append(ids, id)
		}
		if err := rs.Close(); err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := tx.ExecContext(ctx, `DELETE FROM search_fts WHERE rowid=?`, id); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM search_fts_map WHERE chunk_id IN (SELECT id FROM chunks WHERE wiki_id IS NOT NULL)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM chunks WHERE wiki_id IS NOT NULL`); err != nil {
			return err
		}
		for _, in := range inputs {
			if err := IndexWikiRevisionTx(ctx, tx, in); err != nil {
				return err
			}
		}
		return nil
	})
	return len(inputs), err
}
