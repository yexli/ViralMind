package product

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"viralmind/internal/domain"
	"viralmind/internal/platform"
	"viralmind/internal/store/sqlite"
)

const (
	maxNameRunes    = 80
	maxDescRunes    = 2000
	maxTags         = 20
	maxTagRunes     = 24
	maxFactsPerKind = 50
	maxFactRunes    = 300
)

type Service struct {
	db    *sqlite.DB
	paths platform.Paths
}

func NewService(db *sqlite.DB, paths platform.Paths) *Service { return &Service{db: db, paths: paths} }

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func nowStamp() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func (s *Service) ImportImage(ctx context.Context, data []byte) (domain.Asset, error) {
	info, err := ValidateImage(data)
	if err != nil {
		return domain.Asset{}, err
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	rel := filepath.ToSlash(filepath.Join("assets", "products", hash+info.Ext))
	abs, err := s.paths.WithinRoot(filepath.Join(s.paths.Root, filepath.FromSlash(rel)))
	if err != nil {
		return domain.Asset{}, domain.Err("INVALID_PATH", "图片存储路径不安全。")
	}
	if err := s.ensureAssetFile(abs, data); err != nil {
		return domain.Asset{}, domain.ErrWrap("ASSET_WRITE_FAILED", "无法保存图片文件。", err)
	}
	now := nowStamp()
	id := uuid.NewString()
	var asset domain.Asset
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO assets(id,hash,rel_path,mime,size,width,height,created_at) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(hash) DO NOTHING`, id, hash, rel, info.Mime, len(data), info.Width, info.Height, now)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			err = tx.QueryRowContext(ctx, `SELECT id,hash,rel_path,mime,size,width,height,created_at FROM assets WHERE hash=?`, hash).Scan(&asset.ID, &asset.Hash, &asset.RelPath, &asset.Mime, &asset.Size, &asset.Width, &asset.Height, &asset.CreatedAt)
			return err
		}
		asset = domain.Asset{ID: id, Hash: hash, RelPath: rel, Mime: info.Mime, Size: len(data), Width: info.Width, Height: info.Height, CreatedAt: now}
		return nil
	})
	if err != nil {
		return domain.Asset{}, domain.ErrWrap("ASSET_DB_FAILED", "无法登记图片资产。", err)
	}
	return asset, nil
}

func (s *Service) ensureAssetFile(target string, data []byte) error {
	if st, err := os.Stat(target); err == nil && st.Size() == int64(len(data)) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.paths.Tmp, "asset-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		if _, statErr := os.Stat(target); statErr == nil {
			return nil
		}
		return err
	}
	return nil
}

func (s *Service) GetAsset(ctx context.Context, id string) (domain.Asset, error) {
	var a domain.Asset
	err := s.db.QueryRowContext(ctx, `SELECT id,hash,rel_path,mime,size,width,height,created_at FROM assets WHERE id=?`, id).Scan(&a.ID, &a.Hash, &a.RelPath, &a.Mime, &a.Size, &a.Width, &a.Height, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Asset{}, domain.Err(domain.CodeNotFound, "图片不存在。")
	}
	if err != nil {
		return domain.Asset{}, err
	}
	return a, nil
}

func (s *Service) ReadAsset(ctx context.Context, id string) ([]byte, string, error) {
	a, err := s.GetAsset(ctx, id)
	if err != nil {
		return nil, "", err
	}
	abs, err := s.paths.WithinRoot(filepath.Join(s.paths.Root, filepath.FromSlash(a.RelPath)))
	if err != nil {
		return nil, "", domain.Err("INVALID_PATH", "图片路径不安全。")
	}
	b, err := os.ReadFile(abs)
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", domain.Err(domain.CodeNotFound, "图片文件已丢失。")
	}
	if err != nil {
		return nil, "", err
	}
	return b, a.Mime, nil
}

func normalizeTag(raw string) (normalized, display string, err error) {
	display = strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	if display == "" {
		return "", "", domain.Err("INVALID_TAG", "标签不能为空。")
	}
	if utf8.RuneCountInString(display) > maxTagRunes {
		return "", "", domain.Err("INVALID_TAG", "单个标签不能超过 24 个字符。")
	}
	return strings.ToLower(display), display, nil
}

type cleanInput struct {
	name, description, assetID string
	tags                       []string
	normalizedTags             []string
	facts                      []domain.ProductFactInput
}

func cleanProductInput(in domain.ProductInput) (cleanInput, error) {
	var c cleanInput
	c.name = strings.TrimSpace(in.Name)
	if c.name == "" {
		return c, domain.Err(domain.CodeInvalid, "请填写产品名称。")
	}
	if utf8.RuneCountInString(c.name) > maxNameRunes {
		return c, domain.Err(domain.CodeInvalid, "产品名称不能超过 80 个字符。")
	}
	c.description = strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(c.description) > maxDescRunes {
		return c, domain.Err(domain.CodeInvalid, "产品说明不能超过 2000 个字符。")
	}
	c.assetID = strings.TrimSpace(in.ImageAssetID)
	if c.assetID == "" {
		return c, domain.Err(domain.CodeInvalid, "请先选择产品白底图。")
	}
	seenTag := map[string]bool{}
	for _, raw := range in.Tags {
		norm, disp, err := normalizeTag(raw)
		if err != nil {
			return c, err
		}
		if seenTag[norm] {
			continue
		}
		seenTag[norm] = true
		c.normalizedTags = append(c.normalizedTags, norm)
		c.tags = append(c.tags, disp)
	}
	if len(c.tags) == 0 {
		return c, domain.Err(domain.CodeInvalid, "请至少添加一个产品标签。")
	}
	if len(c.tags) > maxTags {
		return c, domain.Err(domain.CodeInvalid, "产品标签最多 20 个。")
	}
	counts := map[string]int{}
	seenFact := map[string]bool{}
	for _, f := range in.Facts {
		kind := strings.TrimSpace(f.Kind)
		if kind != "confirmed" && kind != "forbidden" {
			return c, domain.Err(domain.CodeInvalid, "事实类型必须为已确认卖点或禁用说法。")
		}
		text := strings.TrimSpace(f.Text)
		if text == "" {
			continue
		}
		if utf8.RuneCountInString(text) > maxFactRunes {
			return c, domain.Err(domain.CodeInvalid, "单条卖点或禁用说法不能超过 300 个字符。")
		}
		key := kind + "\x00" + strings.ToLower(text)
		if seenFact[key] {
			continue
		}
		seenFact[key] = true
		counts[kind]++
		if counts[kind] > maxFactsPerKind {
			return c, domain.Err(domain.CodeInvalid, "已确认卖点或禁用说法各最多 50 条。")
		}
		c.facts = append(c.facts, domain.ProductFactInput{ID: strings.TrimSpace(f.ID), Kind: kind, Text: text})
	}
	return c, nil
}
