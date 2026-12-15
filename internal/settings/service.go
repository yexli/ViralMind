package settings

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"viralmind/internal/domain"
	"viralmind/internal/store/sqlite"
)

type Service struct{ db *sqlite.DB }

func NewService(db *sqlite.DB) *Service { return &Service{db: db} }

func (s *Service) Get(ctx context.Context) (domain.AppSettings, error) {
	var out domain.AppSettings
	rows, err := s.db.QueryContext(ctx, `SELECT key,value FROM settings WHERE key IN ('default.mode','default.scope','default.strength','default.quantity','auto.analyze','auto.wiki','vision.upload_enabled')`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return out, err
		}
		switch k {
		case "default.mode":
			out.DefaultMode = v
		case "default.scope":
			out.DefaultScope = v
		case "default.strength":
			out.DefaultStrength = v
		case "default.quantity":
			out.DefaultQuantity, _ = strconv.Atoi(v)
		case "auto.analyze":
			out.AutoAnalyze = v == "1"
		case "auto.wiki":
			out.AutoWiki = v == "1"
		case "vision.upload_enabled":
			out.VisionUploadEnabled = v == "1"
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	if out.DefaultMode == "" {
		out.DefaultMode = "smart"
	}
	if out.DefaultScope == "" {
		out.DefaultScope = "smart"
	}
	if out.DefaultStrength == "" {
		out.DefaultStrength = "smart"
	}
	if out.DefaultQuantity == 0 {
		out.DefaultQuantity = 3
	}
	return out, nil
}

func oneOf(v string, values ...string) bool {
	for _, x := range values {
		if v == x {
			return true
		}
	}
	return false
}

func (s *Service) Save(ctx context.Context, in domain.AppSettings) (domain.AppSettings, error) {
	if !oneOf(in.DefaultMode, "smart", "quick") {
		return domain.AppSettings{}, domain.Err(domain.CodeInvalid, "工作模式只能为智能创意或快速创意。")
	}
	if !oneOf(in.DefaultScope, "smart", "current", "similar", "all") {
		return domain.AppSettings{}, domain.Err(domain.CodeInvalid, "知识范围选项无效。")
	}
	if !oneOf(in.DefaultStrength, "smart", "reuse", "recombine", "breakthrough") {
		return domain.AppSettings{}, domain.Err(domain.CodeInvalid, "创新强度选项无效。")
	}
	if in.DefaultQuantity < 1 || in.DefaultQuantity > 3 {
		return domain.AppSettings{}, domain.Err(domain.CodeInvalid, "一次生成数量只能为 1–3 条。")
	}
	b := func(v bool) string {
		if v {
			return "1"
		}
		return "0"
	}
	vals := map[string]string{"default.mode": in.DefaultMode, "default.scope": in.DefaultScope, "default.strength": in.DefaultStrength, "default.quantity": strconv.Itoa(in.DefaultQuantity), "auto.analyze": b(in.AutoAnalyze), "auto.wiki": b(in.AutoWiki), "vision.upload_enabled": b(in.VisionUploadEnabled)}
	err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		for k, v := range vals {
			if _, err := tx.ExecContext(ctx, `INSERT INTO settings(key,value,updated_at) VALUES(?,?,strftime('%Y-%m-%dT%H:%M:%fZ','now')) ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at`, k, v); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return domain.AppSettings{}, ae
		}
		return domain.AppSettings{}, err
	}
	return s.Get(ctx)
}
