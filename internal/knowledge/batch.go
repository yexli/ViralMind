package knowledge

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"viralmind/internal/domain"
)

func normalizeBatchMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "delimiter":
		return "delimiter"
	case "whole":
		return "whole"
	case "line":
		return "line"
	default:
		return ""
	}
}

func validateBatchDelimiter(mode, delimiter string) (string, error) {
	if mode != "delimiter" {
		return "", nil
	}
	delimiter = strings.TrimSpace(delimiter)
	if delimiter == "" {
		delimiter = "---"
	}
	if strings.ContainsAny(delimiter, "\r\n") {
		return "", domain.Err(domain.CodeInvalid, "分隔符必须独占一行且不能包含换行。")
	}
	if utf8.RuneCountInString(delimiter) > 80 {
		return "", domain.Err(domain.CodeInvalid, "分隔符不能超过 80 个字符。")
	}
	return delimiter, nil
}

// splitBatchText splits by a delimiter line (delimiter line itself excluded) or
// by non-empty lines. Other whitespace is preserved verbatim.
func splitBatchText(text, mode, delimiter string) ([]string, error) {
	switch mode {
	case "whole":
		return []string{text}, nil
	case "line":
		lines := strings.Split(text, "\n")
		out := make([]string, 0, len(lines))
		for _, line := range lines {
			line = strings.TrimSuffix(line, "\r")
			if strings.TrimSpace(line) == "" {
				continue
			}
			out = append(out, line)
		}
		return out, nil
	case "delimiter":
		var out []string
		var b strings.Builder
		for i := 0; i < len(text); {
			j := strings.IndexByte(text[i:], '\n')
			var line string
			var next int
			if j < 0 {
				line = text[i:]
				next = len(text)
			} else {
				next = i + j + 1
				line = text[i:next]
			}
			cmp := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
			if strings.TrimSpace(cmp) == delimiter {
				if strings.TrimSpace(b.String()) != "" {
					out = append(out, b.String())
				}
				b.Reset()
			} else {
				b.WriteString(line)
			}
			i = next
		}
		if strings.TrimSpace(b.String()) != "" {
			out = append(out, b.String())
		}
		return out, nil
	default:
		return nil, domain.Err(domain.CodeInvalid, "不支持的批量导入分隔方式。")
	}
}

func productName(ctx context.Context, q queryer, id string) (string, error) {
	var name string
	if err := q.QueryRowContext(ctx, `SELECT name FROM products WHERE id=? AND deleted_at IS NULL`, id).Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", domain.Err(domain.CodeInvalid, "关联产品不存在或已删除。")
		}
		return "", err
	}
	return name, nil
}

func hasSameSource(ctx context.Context, q queryer, productID, sourceURL, excludeHash string) (bool, error) {
	if sourceURL == "" {
		return false, nil
	}
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision WHERE c.product_id=? AND c.deleted_at IS NULL AND r.source_url=? AND r.raw_sha256<>?`, productID, sourceURL, excludeHash).Scan(&n)
	return n > 0, err
}

// PreviewBatch is read-only: it splits, validates, shows head/tail excerpts, and
// flags exact duplicates and same-source cases without writing anything.
func (s *CaseService) PreviewBatch(ctx context.Context, req domain.BatchPreviewRequest) (domain.BatchPreview, error) {
	mode := normalizeBatchMode(req.Mode)
	if mode == "" {
		return domain.BatchPreview{}, domain.Err(domain.CodeInvalid, "不支持的批量导入分隔方式。")
	}
	delimiter, err := validateBatchDelimiter(mode, req.Delimiter)
	if err != nil {
		return domain.BatchPreview{}, err
	}
	if err := validateSourceURL(strings.TrimSpace(req.SourceURL)); err != nil {
		return domain.BatchPreview{}, err
	}
	if utf8.RuneCountInString(strings.TrimSpace(req.Note)) > maxCaseNoteRunes {
		return domain.BatchPreview{}, domain.Err(domain.CodeInvalid, "备注不能超过 5000 个字符。")
	}
	pname, err := productName(ctx, s.db, req.ProductID)
	if err != nil {
		return domain.BatchPreview{}, err
	}
	parts, err := splitBatchText(req.Text, mode, delimiter)
	if err != nil {
		return domain.BatchPreview{}, err
	}
	pv := domain.BatchPreview{ProductID: req.ProductID, ProductName: pname, Mode: mode, Delimiter: delimiter, Total: len(parts), Items: make([]domain.BatchItemPreview, 0, len(parts))}
	seen := map[string]int{}
	for i, raw := range parts {
		it := domain.BatchItemPreview{Ordinal: i + 1, RawText: raw, ExcerptHead: firstRunes(strings.TrimSpace(raw), 70), ExcerptTail: lastRunes(strings.TrimSpace(raw), 50), Length: utf8.RuneCountInString(raw)}
		_, cleanErr := cleanCase(domain.CaseSaveInput{ProductID: req.ProductID, RawText: raw, SourceURL: strings.TrimSpace(req.SourceURL), Note: strings.TrimSpace(req.Note)})
		if cleanErr != nil {
			it.State = "invalid"
			it.Message = cleanErr.Error()
			pv.InvalidCount++
			pv.Items = append(pv.Items, it)
			continue
		}
		hash := sha256Hex(raw)
		it.RawSHA256 = hash
		if prev, ok := seen[hash]; ok {
			it.State = "exact_duplicate"
			it.DuplicateOrdinal = prev
			it.Message = "与本批次第 " + fmt.Sprint(prev) + " 条完全重复"
			pv.DuplicateCount++
			pv.Items = append(pv.Items, it)
			continue
		}
		seen[hash] = i + 1
		if dup, err := findDuplicateCase(ctx, s.db, req.ProductID, hash, ""); err != nil {
			return domain.BatchPreview{}, err
		} else if dup != "" {
			it.State = "exact_duplicate"
			it.DuplicateCaseID = dup
			it.Message = "同一产品已存在完全相同的原文"
			pv.DuplicateCount++
			pv.Items = append(pv.Items, it)
			continue
		}
		sources, err := hasSameSource(ctx, s.db, req.ProductID, strings.TrimSpace(req.SourceURL), hash)
		if err != nil {
			return domain.BatchPreview{}, err
		}
		if sources {
			it.State = "same_source"
			it.Message = "同一来源下已有其他拆解，将保留为独立案例"
			pv.SameSourceCount++
		} else {
			it.State = "new"
			pv.NewCount++
		}
		pv.Items = append(pv.Items, it)
	}
	return pv, nil
}

type batchRecord struct {
	ID, ProductID, SourceKind, Mode, Delimiter, SourceURL, Note string
	AllowDuplicates                                             bool
}

func loadBatchRecord(ctx context.Context, q queryer, id string) (batchRecord, error) {
	var b batchRecord
	var ad int
	err := q.QueryRowContext(ctx, `SELECT id,product_id,source_kind,mode,delimiter,source_url,note,allow_duplicates FROM import_batches WHERE id=?`, id).Scan(&b.ID, &b.ProductID, &b.SourceKind, &b.Mode, &b.Delimiter, &b.SourceURL, &b.Note, &ad)
	if errors.Is(err, sql.ErrNoRows) {
		return b, domain.Err(domain.CodeNotFound, "批量导入批次不存在。")
	}
	b.AllowDuplicates = ad != 0
	return b, err
}

// BatchCommit creates one batch record and processes items sequentially with an
// independent transaction and durable state for every item. Repeating the same
// batch id retries only pending/failed work and never duplicates created cases.
func (s *CaseService) BatchCommit(ctx context.Context, req domain.BatchCommitRequest) (domain.BatchCommitResult, error) {
	b, exists, err := s.ensureBatch(ctx, req)
	if err != nil {
		return domain.BatchCommitResult{}, err
	}
	if exists {
		_ = b
	}
	items, err := s.loadBatchItemRecords(ctx, b.ID)
	if err != nil {
		return domain.BatchCommitResult{}, err
	}
	for _, it := range items {
		if it.state == "created" || it.state == "skipped" || it.state == "invalid" {
			continue
		}
		if err := s.processBatchItem(ctx, b, it); err != nil {
			_ = s.markImportItemFailed(ctx, b.ID, it.ordinal, err)
		}
	}
	return s.BatchStatus(ctx, b.ID)
}

func (s *CaseService) ensureBatch(ctx context.Context, req domain.BatchCommitRequest) (batchRecord, bool, error) {
	if strings.TrimSpace(req.BatchID) != "" {
		b, err := loadBatchRecord(ctx, s.db, req.BatchID)
		if err == nil {
			return b, true, nil
		}
		var ae *domain.AppError
		if !errors.As(err, &ae) || ae.Code != domain.CodeNotFound {
			return batchRecord{}, false, err
		}
	}
	mode := normalizeBatchMode(req.Mode)
	if mode == "" {
		return batchRecord{}, false, domain.Err(domain.CodeInvalid, "不支持的批量导入分隔方式。")
	}
	delimiter, err := validateBatchDelimiter(mode, req.Delimiter)
	if err != nil {
		return batchRecord{}, false, err
	}
	if err := validateSourceURL(strings.TrimSpace(req.SourceURL)); err != nil {
		return batchRecord{}, false, err
	}
	if utf8.RuneCountInString(strings.TrimSpace(req.Note)) > maxCaseNoteRunes {
		return batchRecord{}, false, domain.Err(domain.CodeInvalid, "备注不能超过 5000 个字符。")
	}
	if _, err := productName(ctx, s.db, req.ProductID); err != nil {
		return batchRecord{}, false, err
	}
	parts, err := splitBatchText(req.Text, mode, delimiter)
	if err != nil {
		return batchRecord{}, false, err
	}
	id := strings.TrimSpace(req.BatchID)
	if id == "" {
		id = uuid.NewString()
	}
	b := batchRecord{ID: id, ProductID: req.ProductID, SourceKind: strings.TrimSpace(req.SourceKind), Mode: mode, Delimiter: delimiter, SourceURL: strings.TrimSpace(req.SourceURL), Note: strings.TrimSpace(req.Note), AllowDuplicates: req.AllowDuplicates}
	if b.SourceKind == "" {
		b.SourceKind = "paste"
	}
	now := caseNow()
	// Store all rows atomically; source content is preserved verbatim.
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		ad := 0
		if b.AllowDuplicates {
			ad = 1
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO import_batches(id,product_id,source_kind,mode,delimiter,source_url,note,allow_duplicates,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, b.ID, b.ProductID, b.SourceKind, b.Mode, b.Delimiter, b.SourceURL, b.Note, ad, now, now); err != nil {
			return err
		}
		for i, raw := range parts {
			if _, err := tx.ExecContext(ctx, `INSERT INTO import_items(batch_id,ordinal,raw_text,original_hash,state,created_at,updated_at) VALUES(?,?,?,?,'pending',?,?)`, b.ID, i+1, raw, sha256Hex(raw), now, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return batchRecord{}, false, domain.ErrWrap(domain.CodeInternal, "创建批量导入批次失败。", err)
	}
	return b, false, nil
}

type batchItemRecord struct {
	ordinal                       int
	rawText, state, createdCaseID string
}

func (s *CaseService) loadBatchItemRecords(ctx context.Context, batchID string) ([]batchItemRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT ordinal,raw_text,state,COALESCE(created_case_id,'') FROM import_items WHERE batch_id=? ORDER BY ordinal`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []batchItemRecord
	for rows.Next() {
		var it batchItemRecord
		if err := rows.Scan(&it.ordinal, &it.rawText, &it.state, &it.createdCaseID); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *CaseService) markImportItemFailed(ctx context.Context, batchID string, ordinal int, cause error) error {
	msg := "导入失败，请重试。"
	if cause != nil {
		msg = firstRunes(cause.Error(), 500)
	}
	_, err := s.db.ExecContext(ctx, `UPDATE import_items SET state='failed',error=?,updated_at=? WHERE batch_id=? AND ordinal=? AND state IN ('pending','failed')`, msg, caseNow(), batchID, ordinal)
	return err
}

func (s *CaseService) processBatchItem(ctx context.Context, b batchRecord, it batchItemRecord) error {
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		var state string
		var createdCase string
		if err := tx.QueryRowContext(ctx, `SELECT state,COALESCE(created_case_id,'') FROM import_items WHERE batch_id=? AND ordinal=?`, b.ID, it.ordinal).Scan(&state, &createdCase); err != nil {
			return err
		}
		if state != "pending" && state != "failed" {
			return nil
		}
		now := caseNow()
		if err := ensureActiveProductTx(ctx, tx, b.ProductID); err != nil {
			return err
		}
		c, err := cleanCase(domain.CaseSaveInput{ProductID: b.ProductID, RawText: it.rawText, SourceURL: b.SourceURL, Note: b.Note})
		if err != nil {
			_, uerr := tx.ExecContext(ctx, `UPDATE import_items SET state='invalid',error=?,updated_at=? WHERE batch_id=? AND ordinal=?`, firstRunes(err.Error(), 500), now, b.ID, it.ordinal)
			if uerr != nil {
				return uerr
			}
			return nil
		}
		if !b.AllowDuplicates {
			dup, err := findDuplicateCase(ctx, tx, b.ProductID, c.SHA256, "")
			if err != nil {
				return err
			}
			if dup != "" {
				_, uerr := tx.ExecContext(ctx, `UPDATE import_items SET state='skipped',created_case_id=?,error=?,updated_at=? WHERE batch_id=? AND ordinal=?`, dup, "同一产品已存在完全相同的原文，已跳过", now, b.ID, it.ordinal)
				return uerr
			}
		}
		id := uuid.NewString()
		if _, err := tx.ExecContext(ctx, `INSERT INTO cases(id,product_id,current_revision,created_at,updated_at) VALUES(?,?,1,?,?)`, id, b.ProductID, now, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO case_revisions(id,case_id,revision,title,raw_text,raw_sha256,source_url,note,created_at) VALUES(?,?,1,'',?,?,?,?,?)`, uuid.NewString(), id, c.RawText, c.SHA256, c.SourceURL, c.Note, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE import_items SET state='created',created_case_id=?,error='',updated_at=? WHERE batch_id=? AND ordinal=?`, id, now, b.ID, it.ordinal); err != nil {
			return err
		}
		return nil
	})
}

func (s *CaseService) BatchStatus(ctx context.Context, batchID string) (domain.BatchCommitResult, error) {
	b, err := loadBatchRecord(ctx, s.db, batchID)
	if err != nil {
		return domain.BatchCommitResult{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT ordinal,state,COALESCE(created_case_id,''),error FROM import_items WHERE batch_id=? ORDER BY ordinal`, batchID)
	if err != nil {
		return domain.BatchCommitResult{}, err
	}
	defer rows.Close()
	res := domain.BatchCommitResult{BatchID: b.ID, ProductID: b.ProductID, Items: []domain.BatchItemResult{}}
	for rows.Next() {
		var it domain.BatchItemResult
		if err := rows.Scan(&it.Ordinal, &it.State, &it.CaseID, &it.Error); err != nil {
			return domain.BatchCommitResult{}, err
		}
		res.Total++
		switch it.State {
		case "created":
			res.Created++
		case "skipped":
			res.Skipped++
		case "failed":
			res.Failed++
		case "invalid":
			res.Invalid++
		case "pending":
			res.Pending++
		case "running":
			res.Pending++
		}
		res.Items = append(res.Items, it)
	}
	return res, rows.Err()
}

// BatchRetry re-enters Commit for a stored batch and only revives failed/pending
// items. Completed/skipped items keep their original state.
func (s *CaseService) BatchRetry(ctx context.Context, batchID string) (domain.BatchCommitResult, error) {
	b, err := loadBatchRecord(ctx, s.db, batchID)
	if err != nil {
		return domain.BatchCommitResult{}, err
	}
	items, err := s.loadBatchItemRecords(ctx, b.ID)
	if err != nil {
		return domain.BatchCommitResult{}, err
	}
	for _, it := range items {
		if it.state != "failed" && it.state != "pending" {
			continue
		}
		if err := s.processBatchItem(ctx, b, it); err != nil {
			_ = s.markImportItemFailed(ctx, b.ID, it.ordinal, err)
		}
	}
	return s.BatchStatus(ctx, b.ID)
}
