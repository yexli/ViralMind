package model

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"viralmind/internal/domain"
	"viralmind/internal/platform/credentials"
	"viralmind/internal/store/sqlite"
)

type Service struct {
	db    *sqlite.DB
	creds credentials.Store
}

func NewService(db *sqlite.DB, creds credentials.Store) *Service {
	return &Service{db: db, creds: creds}
}

type profileRow struct {
	ID, DisplayName, Protocol, BaseURL, Model, CredentialRef, CapsJSON, Fingerprint, VerifiedAt, CreatedAt, UpdatedAt string
	Dimension                                                                                                         int
}

func nowModel() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func normalizeProtocol(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "", "openai", "openai-compatible", "openai_compatible":
		return "openai"
	case "rerank", "reranker":
		return "rerank"
	default:
		return ""
	}
}

func normalizeModelInput(in domain.ModelProfileInput) (domain.ModelProfileInput, error) {
	in.ID = strings.TrimSpace(in.ID)
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	in.BaseURL = strings.TrimSpace(in.BaseURL)
	in.Model = strings.TrimSpace(in.Model)
	in.Protocol = normalizeProtocol(in.Protocol)
	if in.Protocol == "" {
		return in, domain.Err(domain.CodeInvalid, "不支持的接口协议；请选择 OpenAI 兼容或供应商 Rerank。")
	}
	if in.DisplayName == "" {
		return in, domain.Err(domain.CodeInvalid, "请填写显示名称。")
	}
	if utf8.RuneCountInString(in.DisplayName) > 80 {
		return in, domain.Err(domain.CodeInvalid, "显示名称不能超过 80 个字符。")
	}
	if in.Model == "" {
		return in, domain.Err(domain.CodeInvalid, "请填写模型 ID。")
	}
	if utf8.RuneCountInString(in.Model) > 200 {
		return in, domain.Err(domain.CodeInvalid, "模型 ID 不能超过 200 个字符。")
	}
	if len(in.APIKey) > 8192 {
		return in, domain.Err(domain.CodeInvalid, "API 密钥过长。")
	}
	u, err := url.Parse(in.BaseURL)
	if err != nil || u.Host == "" {
		return in, domain.Err(domain.CodeInvalid, "请填写有效的服务根地址。")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return in, domain.Err(domain.CodeInvalid, "服务地址不能包含账号、查询参数或片段。")
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	isLoop := host == "127.0.0.1" || host == "localhost" || host == "::1"
	if scheme == "http" {
		if !isLoop || !in.AllowLoopbackHTTP {
			return in, domain.Err(domain.CodeInvalid, "远程模型服务必须使用 HTTPS；HTTP 仅允许明确启用的本机回环地址。")
		}
	} else if scheme != "https" {
		return in, domain.Err(domain.CodeInvalid, "服务地址必须使用 HTTPS（本机回环可显式使用 HTTP）。")
	}
	u.Scheme = scheme
	u.Host = strings.ToLower(u.Host)
	u.Path = strings.TrimRight(u.Path, "/")
	in.BaseURL = u.String()
	return in, nil
}

func decodeCaps(s string) domain.CapabilitySet {
	var c domain.CapabilitySet
	_ = json.Unmarshal([]byte(s), &c)
	return c
}
func encodeCaps(c domain.CapabilitySet) string { b, _ := json.Marshal(c); return string(b) }

func scanProfile(sc interface{ Scan(...any) error }) (profileRow, error) {
	var r profileRow
	err := sc.Scan(&r.ID, &r.DisplayName, &r.Protocol, &r.BaseURL, &r.Model, &r.CredentialRef, &r.CapsJSON, &r.Dimension, &r.Fingerprint, &r.VerifiedAt, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

const profileColumns = `id,display_name,protocol,base_url,model,credential_ref,capabilities_json,dimension,config_fingerprint,verified_at,created_at,updated_at`

func (s *Service) rowByID(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, id string) (profileRow, error) {
	r, err := scanProfile(q.QueryRowContext(ctx, `SELECT `+profileColumns+` FROM model_profiles WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return r, domain.Err(domain.CodeNotFound, "模型连接不存在。")
	}
	return r, err
}

func (s *Service) visionAllowed(ctx context.Context) bool {
	var v string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key='vision.upload_enabled'`).Scan(&v); err != nil {
		return false
	}
	return v == "1"
}

func (s *Service) assignedRoles(ctx context.Context, profileID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT role FROM model_assignments WHERE profile_id=?`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	set := map[string]bool{}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		set[r] = true
	}
	var out []string
	for _, r := range domain.ModelRoles {
		if set[r] {
			out = append(out, r)
		}
	}
	return out, rows.Err()
}

func (s *Service) toPublic(ctx context.Context, r profileRow) (domain.ModelProfile, error) {
	p := domain.ModelProfile{ID: r.ID, DisplayName: r.DisplayName, Protocol: r.Protocol, BaseURL: r.BaseURL, Model: r.Model, Capabilities: decodeCaps(r.CapsJSON), Dimension: r.Dimension, ConfigFingerprint: r.Fingerprint, VerifiedAt: r.VerifiedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, AssignedRoles: []string{}}
	if r.CredentialRef != "" {
		ok, err := s.creds.Exists(ctx, r.CredentialRef)
		if err != nil {
			return p, err
		}
		p.HasCredential = ok
		if ok {
			p.CredentialMask = "••••••••••••"
		}
	}
	roles, err := s.assignedRoles(ctx, r.ID)
	if err != nil {
		return p, err
	}
	if roles != nil {
		p.AssignedRoles = roles
	}
	return p, nil
}

func (s *Service) Get(ctx context.Context, id string) (domain.ModelProfile, error) {
	r, err := s.rowByID(ctx, s.db, id)
	if err != nil {
		return domain.ModelProfile{}, err
	}
	return s.toPublic(ctx, r)
}

func (s *Service) List(ctx context.Context) ([]domain.ModelProfile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+profileColumns+` FROM model_profiles ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	var list []profileRow
	for rows.Next() {
		r, err := scanProfile(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, r)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	out := make([]domain.ModelProfile, 0, len(list))
	for _, r := range list {
		p, err := s.toPublic(ctx, r)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *Service) Assignments(ctx context.Context) (domain.ModelAssignments, error) {
	var a domain.ModelAssignments
	rows, err := s.db.QueryContext(ctx, `SELECT role,profile_id FROM model_assignments`)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var role, pid string
		if err := rows.Scan(&role, &pid); err != nil {
			return a, err
		}
		switch role {
		case domain.RoleChat:
			a.Chat = pid
		case domain.RoleEmbedding:
			a.Embedding = pid
		case domain.RoleVision:
			a.Vision = pid
		case domain.RoleRerank:
			a.Rerank = pid
		}
	}
	return a, rows.Err()
}

func validRole(role string) bool {
	for _, r := range domain.ModelRoles {
		if r == role {
			return true
		}
	}
	return false
}

// Test probes an unsaved candidate or an existing profile. It never writes DB state.
func (s *Service) Test(ctx context.Context, in domain.ModelProfileInput) (domain.ModelTestReport, error) {
	clean, err := normalizeModelInput(in)
	if err != nil {
		return domain.ModelTestReport{}, err
	}
	key := strings.TrimSpace(in.APIKey)
	if clean.ID != "" {
		r, err := s.rowByID(ctx, s.db, clean.ID)
		if err != nil {
			return domain.ModelTestReport{}, err
		}
		if key == "" {
			if r.Protocol != clean.Protocol || r.BaseURL != clean.BaseURL || r.Model != clean.Model {
				return domain.ModelTestReport{}, domain.Err(domain.CodeInvalid, "服务地址、协议或模型已变更，请重新输入 API Key；旧密钥不会发送到新地址。")
			}
			key, err = s.creds.Get(ctx, r.CredentialRef)
			if err != nil {
				return domain.ModelTestReport{}, domain.Err(domain.CodeInvalid, "没有可用的 API 密钥，请重新输入。")
			}
		}
	}
	if key == "" {
		return domain.ModelTestReport{}, domain.Err(domain.CodeInvalid, "请填写 API 密钥。")
	}
	return ProbeCapabilities(ctx, clean, key, s.visionAllowed(ctx)), nil
}

// Save persists a profile and its DPAPI secret. Changing endpoint identity without
// a new key is rejected so an old secret is never forwarded to a new address.
func (s *Service) Save(ctx context.Context, in domain.ModelProfileInput) (domain.ModelProfile, error) {
	clean, err := normalizeModelInput(in)
	if err != nil {
		return domain.ModelProfile{}, err
	}
	key := strings.TrimSpace(in.APIKey)
	now := nowModel()
	if clean.ID == "" {
		if key == "" {
			return domain.ModelProfile{}, domain.Err(domain.CodeInvalid, "请填写 API 密钥。")
		}
		ref := "model_" + uuid.NewString()
		if err := s.creds.Set(ctx, ref, key); err != nil {
			return domain.ModelProfile{}, domain.ErrWrap("CREDENTIAL_WRITE_FAILED", "无法安全保存 API 密钥。", err)
		}
		id := uuid.NewString()
		err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO model_profiles(id,display_name,protocol,base_url,model,credential_ref,capabilities_json,dimension,config_fingerprint,verified_at,created_at,updated_at) VALUES(?,?,?,?,?,?,'{}',0,?,'',?,?)`, id, clean.DisplayName, clean.Protocol, clean.BaseURL, clean.Model, ref, ConfigFingerprint(clean.Protocol, clean.BaseURL, clean.Model), now, now)
			return err
		})
		if err != nil {
			_ = s.creds.Delete(ctx, ref)
			return domain.ModelProfile{}, domain.ErrWrap(domain.CodeInternal, "保存模型连接失败。", err)
		}
		return s.Get(ctx, id)
	}
	old, err := s.rowByID(ctx, s.db, clean.ID)
	if err != nil {
		return domain.ModelProfile{}, err
	}
	changedConn := old.Protocol != clean.Protocol || old.BaseURL != clean.BaseURL || old.Model != clean.Model
	if changedConn && key == "" {
		return domain.ModelProfile{}, domain.Err(domain.CodeInvalid, "服务地址、协议或模型已变更，请重新输入 API Key；旧密钥不会发送到新地址。")
	}
	newRef := old.CredentialRef
	newSecret := false
	if key != "" {
		newRef = "model_" + uuid.NewString()
		newSecret = true
		if err := s.creds.Set(ctx, newRef, key); err != nil {
			return domain.ModelProfile{}, domain.ErrWrap("CREDENTIAL_WRITE_FAILED", "无法安全保存 API 密钥。", err)
		}
	}
	capsJSON, dim, verified := old.CapsJSON, old.Dimension, old.VerifiedAt
	if changedConn {
		capsJSON = "{}"
		dim = 0
		verified = ""
	}
	fp := ConfigFingerprint(clean.Protocol, clean.BaseURL, clean.Model)
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE model_profiles SET display_name=?,protocol=?,base_url=?,model=?,credential_ref=?,capabilities_json=?,dimension=?,config_fingerprint=?,verified_at=?,updated_at=? WHERE id=?`, clean.DisplayName, clean.Protocol, clean.BaseURL, clean.Model, newRef, capsJSON, dim, fp, verified, now, clean.ID); err != nil {
			return err
		}
		if changedConn {
			if _, err := tx.ExecContext(ctx, `DELETE FROM model_assignments WHERE profile_id=?`, clean.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if newSecret {
			_ = s.creds.Delete(ctx, newRef)
		}
		return domain.ModelProfile{}, domain.ErrWrap(domain.CodeInternal, "更新模型连接失败。", err)
	}
	if newSecret && old.CredentialRef != "" && old.CredentialRef != newRef {
		_ = s.creds.Delete(ctx, old.CredentialRef)
	}
	return s.Get(ctx, clean.ID)
}

func (s *Service) Verify(ctx context.Context, id string) (domain.ModelTestReport, error) {
	r, err := s.rowByID(ctx, s.db, id)
	if err != nil {
		return domain.ModelTestReport{}, err
	}
	key, err := s.creds.Get(ctx, r.CredentialRef)
	if err != nil {
		return domain.ModelTestReport{}, domain.Err(domain.CodeInvalid, "没有可用的 API 密钥，请重新输入并保存。")
	}
	report := ProbeCapabilities(ctx, domain.ModelProfileInput{ID: id, Protocol: r.Protocol, BaseURL: r.BaseURL, Model: r.Model}, key, s.visionAllowed(ctx))
	if report.OK {
		now := nowModel()
		err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE model_profiles SET capabilities_json=?,dimension=?,config_fingerprint=?,verified_at=?,updated_at=? WHERE id=?`, encodeCaps(report.Capabilities), report.Dimension, report.Fingerprint, now, now, id)
			return err
		})
		if err != nil {
			return report, domain.ErrWrap(domain.CodeInternal, "保存能力检测结果失败。", err)
		}
	}
	return report, nil
}

func (s *Service) Assign(ctx context.Context, role, profileID string) error {
	role = strings.ToLower(strings.TrimSpace(role))
	profileID = strings.TrimSpace(profileID)
	if !validRole(role) {
		return domain.Err(domain.CodeInvalid, "未知的模型角色。")
	}
	now := nowModel()
	if profileID == "" {
		_, err := s.db.ExecContext(ctx, `DELETE FROM model_assignments WHERE role=?`, role)
		return err
	}
	r, err := s.rowByID(ctx, s.db, profileID)
	if err != nil {
		return err
	}
	caps := decodeCaps(r.CapsJSON)
	if r.VerifiedAt == "" || !caps.Supports(role) {
		return domain.Err(domain.CodeInvalid, "该模型尚未通过此角色所需的能力检测，不能分配。请先执行连接检测。")
	}
	if role == domain.RoleVision && !s.visionAllowed(ctx) {
		return domain.Err(domain.CodeInvalid, "请先在数据安全中允许图片理解上传，再分配视觉角色。")
	}
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO model_assignments(role,profile_id,updated_at) VALUES(?,?,?) ON CONFLICT(role) DO UPDATE SET profile_id=excluded.profile_id,updated_at=excluded.updated_at`, role, profileID, now)
		return err
	})
}

func (s *Service) Delete(ctx context.Context, id string) error {
	r, err := s.rowByID(ctx, s.db, id)
	if err != nil {
		return err
	}
	roles, err := s.assignedRoles(ctx, id)
	if err != nil {
		return err
	}
	if len(roles) > 0 {
		return domain.Err(domain.CodeInUse, "此模型仍承担模型角色，请先改绑或解绑后再移除。")
	}
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM model_profiles WHERE id=?`, id)
		return err
	})
	if err != nil {
		return domain.ErrWrap(domain.CodeInternal, "移除模型连接失败。", err)
	}
	if r.CredentialRef != "" {
		_ = s.creds.Delete(ctx, r.CredentialRef)
	}
	return nil
}

// Resolve is the internal port used by other services. It decrypts the API key
// into memory only and must never be returned through a bridge DTO.
func (s *Service) Resolve(ctx context.Context, role string) (domain.ModelProfile, string, error) {
	var pid string
	if err := s.db.QueryRowContext(ctx, `SELECT profile_id FROM model_assignments WHERE role=?`, role).Scan(&pid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ModelProfile{}, "", domain.Err(domain.CodeNotConfigured, "尚未为所需能力分配模型。请前往系统设置完成模型配置。")
		}
		return domain.ModelProfile{}, "", err
	}
	r, err := s.rowByID(ctx, s.db, pid)
	if err != nil {
		return domain.ModelProfile{}, "", err
	}
	caps := decodeCaps(r.CapsJSON)
	if r.VerifiedAt == "" || !caps.Supports(role) {
		return domain.ModelProfile{}, "", domain.Err(domain.CodeNotConfigured, "已分配的模型缺少该角色所需能力，请重新检测并分配。")
	}
	key, err := s.creds.Get(ctx, r.CredentialRef)
	if err != nil {
		return domain.ModelProfile{}, "", domain.Err(domain.CodeInvalid, "模型 API 密钥不可用，请前往系统设置更新凭据。")
	}
	p, err := s.toPublic(ctx, r)
	if err != nil {
		return domain.ModelProfile{}, "", err
	}
	return p, key, nil
}

// ResolveByID decrypts a profile credential for internal model calls. It is not
// exposed over Wails and callers must never include the key in DTOs or logs.
func (s *Service) ResolveByID(ctx context.Context, id string) (domain.ModelProfile, string, error) {
	r, err := s.rowByID(ctx, s.db, id)
	if err != nil {
		return domain.ModelProfile{}, "", err
	}
	key, err := s.creds.Get(ctx, r.CredentialRef)
	if err != nil {
		return domain.ModelProfile{}, "", domain.Err(domain.CodeInvalid, "模型 API 密钥不可用，请前往系统设置更新凭据。")
	}
	p, err := s.toPublic(ctx, r)
	if err != nil {
		return domain.ModelProfile{}, "", err
	}
	return p, key, nil
}

var _ = sort.Strings
