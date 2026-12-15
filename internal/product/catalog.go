package product

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/google/uuid"
	"viralmind/internal/domain"
)

// Save creates or updates a product. Revision advances only when name,
// description, image, tags or facts actually change. Every write is atomic.
func (s *Service) Save(ctx context.Context, in domain.ProductInput) (domain.Product, error) {
	c, err := cleanProductInput(in)
	if err != nil {
		return domain.Product{}, err
	}
	id := strings.TrimSpace(in.ID)
	now := nowStamp()
	var orphanAssetRel string
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		var assetExists int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM assets WHERE id=?`, c.assetID).Scan(&assetExists); err != nil {
			return err
		}
		if assetExists != 1 {
			return domain.Err(domain.CodeInvalid, "产品图片资产不存在，请重新选择图片。")
		}
		if id == "" {
			id = uuid.NewString()
			if _, err := tx.ExecContext(ctx, `INSERT INTO products(id,name,description,image_asset_id,revision,created_at,updated_at) VALUES(?,?,?,?,1,?,?)`, id, c.name, c.description, c.assetID, now, now); err != nil {
				return err
			}
			if err := replaceTags(ctx, tx, id, c.tags, c.normalizedTags, now); err != nil {
				return err
			}
			return replaceFacts(ctx, tx, id, nil, c.facts, now)
		}
		existing, err := getProductQ(ctx, tx, id, false)
		if err != nil {
			return err
		}
		changed := existing.Name != c.name || existing.Description != c.description || existing.ImageAssetID != c.assetID || !sameTagSet(existing.Tags, c.normalizedTags) || !sameFacts(existing.Facts, c.facts)
		if !changed {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `UPDATE products SET name=?,description=?,image_asset_id=?,revision=revision+1,updated_at=? WHERE id=? AND deleted_at IS NULL`, c.name, c.description, c.assetID, now, id); err != nil {
			return err
		}
		if err := replaceTags(ctx, tx, id, c.tags, c.normalizedTags, now); err != nil {
			return err
		}
		if err := replaceFacts(ctx, tx, id, existing.Facts, c.facts, now); err != nil {
			return err
		}
		if existing.ImageAssetID != "" && existing.ImageAssetID != c.assetID {
			var refs int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM products WHERE image_asset_id=?`, existing.ImageAssetID).Scan(&refs); err != nil {
				return err
			}
			if refs == 0 {
				if err := tx.QueryRowContext(ctx, `SELECT rel_path FROM assets WHERE id=?`, existing.ImageAssetID).Scan(&orphanAssetRel); err != nil && !errors.Is(err, sql.ErrNoRows) {
					return err
				}
				if _, err := tx.ExecContext(ctx, `DELETE FROM assets WHERE id=?`, existing.ImageAssetID); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return domain.Product{}, ae
		}
		return domain.Product{}, domain.ErrWrap(domain.CodeInternal, "保存产品失败。", err)
	}
	if orphanAssetRel != "" {
		if abs, err := s.paths.WithinRoot(filepath.Join(s.paths.Root, filepath.FromSlash(orphanAssetRel))); err == nil {
			if rmErr := os.Remove(abs); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				return domain.Product{}, domain.ErrWrap("ASSET_CLEANUP", "产品已保存，但旧图片文件清理失败。", rmErr)
			}
		}
	}
	return s.Get(ctx, id)
}

func normalizedOf(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(name)), " "))
}

func sameTagSet(current []domain.Tag, normalized []string) bool {
	if len(current) != len(normalized) {
		return false
	}
	set := map[string]bool{}
	for _, t := range current {
		set[normalizedOf(t.Name)] = true
	}
	for _, n := range normalized {
		if !set[n] {
			return false
		}
	}
	return true
}

func sameFacts(current []domain.ProductFact, next []domain.ProductFactInput) bool {
	if len(current) != len(next) {
		return false
	}
	set := map[string]bool{}
	for _, f := range current {
		set[f.Kind+"\x00"+f.Text] = true
	}
	for _, f := range next {
		if !set[f.Kind+"\x00"+f.Text] {
			return false
		}
	}
	return true
}

func replaceTags(ctx context.Context, tx *sql.Tx, productID string, displays, normalized []string, now string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM product_tags WHERE product_id=?`, productID); err != nil {
		return err
	}
	for i, norm := range normalized {
		var tagID string
		err := tx.QueryRowContext(ctx, `SELECT id FROM tags WHERE normalized_name=?`, norm).Scan(&tagID)
		if errors.Is(err, sql.ErrNoRows) {
			tagID = uuid.NewString()
			if _, err := tx.ExecContext(ctx, `INSERT INTO tags(id,normalized_name,display_name,created_at) VALUES(?,?,?,?)`, tagID, norm, displays[i], now); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO product_tags(product_id,tag_id,created_at) VALUES(?,?,?)`, productID, tagID, now); err != nil {
			return err
		}
	}
	return nil
}

func replaceFacts(ctx context.Context, tx *sql.Tx, productID string, existing []domain.ProductFact, next []domain.ProductFactInput, now string) error {
	known := map[string]bool{}
	for _, f := range existing {
		known[f.ID] = true
	}
	for _, f := range next {
		if f.ID != "" && !known[f.ID] {
			return domain.Err(domain.CodeInvalid, "商品事实标识无效，请刷新后重试。")
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM product_facts WHERE product_id=?`, productID); err != nil {
		return err
	}
	for i, f := range next {
		fid := f.ID
		if fid == "" {
			fid = uuid.NewString()
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO product_facts(id,product_id,kind,text,sort_order,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, fid, productID, f.Kind, f.Text, i, now, now); err != nil {
			return err
		}
	}
	return nil
}

func loadTags(ctx context.Context, q queryer, productID string) ([]domain.Tag, error) {
	rows, err := q.QueryContext(ctx, `SELECT t.id,t.display_name FROM product_tags pt JOIN tags t ON t.id=pt.tag_id WHERE pt.product_id=? ORDER BY t.normalized_name`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Tag{}
	for rows.Next() {
		var t domain.Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func loadFacts(ctx context.Context, q queryer, productID string) ([]domain.ProductFact, error) {
	rows, err := q.QueryContext(ctx, `SELECT id,kind,text FROM product_facts WHERE product_id=? ORDER BY CASE kind WHEN 'confirmed' THEN 0 ELSE 1 END, sort_order, created_at, id`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ProductFact{}
	for rows.Next() {
		var f domain.ProductFact
		if err := rows.Scan(&f.ID, &f.Kind, &f.Text); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func loadAsset(ctx context.Context, q queryer, id string) (*domain.Asset, error) {
	if id == "" {
		return nil, nil
	}
	var a domain.Asset
	err := q.QueryRowContext(ctx, `SELECT id,hash,rel_path,mime,size,width,height,created_at FROM assets WHERE id=?`, id).Scan(&a.ID, &a.Hash, &a.RelPath, &a.Mime, &a.Size, &a.Width, &a.Height, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func getProductQ(ctx context.Context, q queryer, id string, includeDeleted bool) (domain.Product, error) {
	var p domain.Product
	qstr := `SELECT id,name,description,COALESCE(image_asset_id,''),revision,created_at,updated_at FROM products WHERE id=?`
	if !includeDeleted {
		qstr += ` AND deleted_at IS NULL`
	}
	err := q.QueryRowContext(ctx, qstr, id).Scan(&p.ID, &p.Name, &p.Description, &p.ImageAssetID, &p.Revision, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.Err(domain.CodeNotFound, "产品不存在或已删除。")
	}
	if err != nil {
		return domain.Product{}, err
	}
	if p.Tags, err = loadTags(ctx, q, id); err != nil {
		return domain.Product{}, err
	}
	if p.Facts, err = loadFacts(ctx, q, id); err != nil {
		return domain.Product{}, err
	}
	if p.Image, err = loadAsset(ctx, q, p.ImageAssetID); err != nil {
		return domain.Product{}, err
	}
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM cases WHERE product_id=? AND deleted_at IS NULL`, id).Scan(&p.CaseCount); err != nil {
		return domain.Product{}, err
	}
	if err := q.QueryRowContext(ctx, `SELECT count(DISTINCT wp.id) FROM wiki_pages wp WHERE wp.state='ready' AND EXISTS (SELECT 1 FROM wiki_sources ws JOIN cases c ON c.id=ws.case_id AND c.current_revision=ws.case_revision AND c.deleted_at IS NULL WHERE ws.wiki_id=wp.id AND ws.revision=wp.current_revision AND c.product_id=?)`, id).Scan(&p.ExperienceCount); err != nil {
		return domain.Product{}, err
	}
	if err := q.QueryRowContext(ctx, `SELECT count(DISTINCT cv.creative_id) FROM creative_versions cv WHERE cv.product_id=? AND cv.status='succeeded'`, id).Scan(&p.CreativeCount); err != nil {
		return domain.Product{}, err
	}
	return p, nil
}

func (s *Service) Get(ctx context.Context, id string) (domain.Product, error) {
	p, err := getProductQ(ctx, s.db, id, false)
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return domain.Product{}, ae
		}
		return domain.Product{}, err
	}
	return p, nil
}

func (s *Service) List(ctx context.Context) ([]domain.Product, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM products WHERE deleted_at IS NULL ORDER BY updated_at DESC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	out := make([]domain.Product, 0, len(ids))
	for _, id := range ids {
		p, err := s.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *Service) DeleteImpact(ctx context.Context, id string) (domain.ProductDeleteImpact, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT name FROM products WHERE id=? AND deleted_at IS NULL`, id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ProductDeleteImpact{}, domain.Err(domain.CodeNotFound, "产品不存在或已删除。")
	}
	if err != nil {
		return domain.ProductDeleteImpact{}, err
	}
	var cases int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM cases WHERE product_id=? AND deleted_at IS NULL`, id).Scan(&cases); err != nil {
		return domain.ProductDeleteImpact{}, err
	}
	impact := domain.ProductDeleteImpact{ProductID: id, Name: name, CaseCount: cases, CanDelete: cases == 0}
	if cases > 0 {
		impact.Reason = fmt.Sprintf("此产品关联 %d 条原始案例。请先重新关联或处理这些案例后再删除。", cases)
	}
	return impact, nil
}

func (s *Service) Delete(ctx context.Context, id string, confirmed bool) error {
	var assetID, relPath string
	err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		p, err := getProductQ(ctx, tx, id, false)
		if err != nil {
			return err
		}
		var cases int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM cases WHERE product_id=? AND deleted_at IS NULL`, id).Scan(&cases); err != nil {
			return err
		}
		if cases > 0 {
			return domain.Err(domain.CodeInUse, fmt.Sprintf("此产品关联 %d 条原始案例。请先重新关联或处理这些案例后再删除。", cases))
		}
		if !confirmed {
			return domain.Err(domain.CodeBlocked, "删除产品前需要明确确认。")
		}
		now := nowStamp()
		assetID = p.ImageAssetID
		if _, err := tx.ExecContext(ctx, `UPDATE products SET deleted_at=?,updated_at=?,image_asset_id=NULL WHERE id=?`, now, now, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM product_tags WHERE product_id=?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM product_facts WHERE product_id=?`, id); err != nil {
			return err
		}
		if assetID != "" {
			var refs int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM products WHERE image_asset_id=?`, assetID).Scan(&refs); err != nil {
				return err
			}
			if refs == 0 {
				if err := tx.QueryRowContext(ctx, `SELECT rel_path FROM assets WHERE id=?`, assetID).Scan(&relPath); err != nil {
					if !errors.Is(err, sql.ErrNoRows) {
						return err
					}
					relPath = ""
				}
				if _, err := tx.ExecContext(ctx, `DELETE FROM assets WHERE id=?`, assetID); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return ae
		}
		return domain.ErrWrap(domain.CodeInternal, "删除产品失败。", err)
	}
	if relPath != "" {
		abs, err := s.paths.WithinRoot(filepath.Join(s.paths.Root, filepath.FromSlash(relPath)))
		if err == nil {
			if rmErr := os.Remove(abs); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				return domain.ErrWrap("ASSET_CLEANUP", "产品已删除，但图片文件清理失败。", rmErr)
			}
		}
	}
	return nil
}

// sortedNames is a small helper for deterministic diffs in tests and snapshots.
func sortedNames(tags []domain.Tag) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, t.Name)
	}
	sort.Strings(out)
	return out
}
