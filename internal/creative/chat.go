package creative

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"viralmind/internal/domain"
	"viralmind/internal/model"
)

type turnPrep struct {
	TurnID, SessionID string
	Req               domain.ChatRequest
	Snapshot          domain.ProductSnapshot
	Iteration         *iterationContext
}

type turnPlan struct {
	ScopeUsed, StrengthUsed, Query string
	Evidence                       []evidenceItem
}

func defaultSetting(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, key, fallback string) string {
	var v string
	if err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key=?`, key).Scan(&v); err == nil && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

func normalizeChatRequest(ctx context.Context, q *sql.DB, req *domain.ChatRequest) error {
	if req.Mode == "" {
		req.Mode = defaultSetting(ctx, q, "default.mode", "smart")
	}
	if req.Scope == "" {
		req.Scope = defaultSetting(ctx, q, "default.scope", "smart")
	}
	if req.Strength == "" {
		req.Strength = defaultSetting(ctx, q, "default.strength", "smart")
	}
	if req.Count == 0 {
		if n, err := strconvAtoi(defaultSetting(ctx, q, "default.quantity", "3")); err == nil {
			req.Count = n
		}
	}
	if req.Count == 0 {
		req.Count = 3
	}
	switch req.Mode {
	case "smart", "quick":
	default:
		return domain.Err(domain.CodeInvalid, "工作模式只能为智能创意或快速创意。")
	}
	switch req.Scope {
	case "smart", "current", "similar", "all":
	default:
		return domain.Err(domain.CodeInvalid, "知识范围选项无效。")
	}
	switch req.Strength {
	case "smart", "reuse", "recombine", "breakthrough":
	default:
		return domain.Err(domain.CodeInvalid, "创新强度选项无效。")
	}
	if req.Count < 1 || req.Count > 3 {
		return domain.Err(domain.CodeInvalid, "一次生成数量只能为 1–3 条。")
	}
	req.Message = strings.TrimSpace(req.Message)
	if utf8.RuneCountInString(req.Message) > 5000 {
		return domain.Err(domain.CodeInvalid, "创作要求过长（最多 5000 字）。")
	}
	br := &req.Brief
	br.Audience = cleanOneLine(br.Audience, 100)
	br.Notes = strings.TrimSpace(br.Notes)
	if utf8.RuneCountInString(br.Notes) > 1500 {
		return domain.Err(domain.CodeInvalid, "补充说明不能超过 1500 字。")
	}
	if br.DurationSec < 0 || br.DurationSec > 600 {
		return domain.Err(domain.CodeInvalid, "视频时长必须在 1–600 秒之间，或留空。")
	}
	var rs []string
	seen := map[string]bool{}
	for _, r := range br.Restrictions {
		r = cleanOneLine(r, 100)
		if r == "" || seen[r] {
			continue
		}
		seen[r] = true
		rs = append(rs, r)
	}
	br.Restrictions = rs
	if len(rs) > 10 {
		return domain.Err(domain.CodeInvalid, "拍摄限制最多 10 条。")
	}
	if req.Message == "" && br.Audience == "" && len(br.Restrictions) == 0 && br.Notes == "" {
		return domain.Err(domain.CodeInvalid, "请描述你的创作想法，或填写本次创作要求。")
	}
	if req.Message == "" {
		req.Message = "请根据本次创作要求生成创意。"
	}
	return nil
}

func strconvAtoi(s string) (int, error) {
	n := 0
	if s == "" {
		return 0, errors.New("empty")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, errors.New("not number")
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}

func productSnapshotFromProduct(p domain.Product) domain.ProductSnapshot {
	return domain.ProductSnapshot{ID: p.ID, Name: p.Name, Description: p.Description, Revision: p.Revision, Tags: p.Tags, Facts: p.Facts}
}

func historyForPrompt(ctx context.Context, q *sql.DB, sessionID, excludeTurn string) []historyTurn {
	rows, err := q.QueryContext(ctx, `SELECT t.user_text, COALESCE((SELECT content FROM messages m WHERE m.turn_id=t.id AND m.role='assistant' ORDER BY m.created_at DESC, m.rowid DESC LIMIT 1), '') FROM turns t WHERE t.session_id=? AND t.id<>? AND t.state='succeeded' ORDER BY t.created_at DESC, t.rowid DESC LIMIT 4`, sessionID, excludeTurn)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []historyTurn
	for rows.Next() {
		var h historyTurn
		if rows.Scan(&h.User, &h.Assistant) != nil {
			continue
		}
		h.User = cleanOneLine(h.User, 500)
		h.Assistant = cleanOneLine(h.Assistant, 500)
		out = append(out, h)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// StartChat validates inputs, snapshots product facts, persists the user turn,
// then launches asynchronous generation. One session is permanently bound to one product.
func (s *Service) StartChat(ctx context.Context, in domain.ChatRequest) (domain.ChatStartResult, error) {
	if s.closing.Load() {
		return domain.ChatStartResult{}, domain.Err(domain.CodeCancelled, "应用正在关闭，无法开始生成。")
	}
	req := in
	var iter *iterationContext
	if strings.TrimSpace(req.ParentVersionID) != "" {
		it, ierr := s.loadIterationBase(ctx, req.ParentVersionID)
		if ierr != nil {
			return domain.ChatStartResult{}, ierr
		}
		var baseSession, baseProduct string
		if ierr = s.db.QueryRowContext(ctx, `SELECT session_id,product_id FROM creative_versions WHERE id=?`, req.ParentVersionID).Scan(&baseSession, &baseProduct); ierr != nil {
			return domain.ChatStartResult{}, ierr
		}
		if req.SessionID == "" {
			req.SessionID = baseSession
		}
		if req.ProductID == "" {
			req.ProductID = baseProduct
		}
		if req.SessionID != baseSession || req.ProductID != baseProduct {
			return domain.ChatStartResult{}, domain.Err(domain.CodeConflict, "迭代必须沿用父版的会话与产品。切换产品或会话会开启新创意，不会改写父版。")
		}
		if req.Count == 0 {
			req.Count = 1
		}
		if req.Direction == "" {
			return domain.ChatStartResult{}, domain.Err(domain.CodeInvalid, "迭代需要选择一个优化方向。")
		}
		req.Direction = strings.ToLower(strings.TrimSpace(req.Direction))
		if !domain.ValidIterationDirection(req.Direction) {
			return domain.ChatStartResult{}, domain.Err(domain.CodeInvalid, "请选择有效的优化方向。")
		}
		iter = it
	}
	if err := normalizeChatRequest(ctx, s.db.DB, &req); err != nil {
		return domain.ChatStartResult{}, err
	}
	if iter != nil && req.Count != 1 {
		return domain.ChatStartResult{}, domain.Err(domain.CodeInvalid, "一次创意迭代只生成 1 个新版本。")
	}
	sessionID := strings.TrimSpace(req.SessionID)
	productID := strings.TrimSpace(req.ProductID)
	if sessionID != "" {
		var sp string
		if err := s.db.QueryRowContext(ctx, `SELECT product_id FROM sessions WHERE id=?`, sessionID).Scan(&sp); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return domain.ChatStartResult{}, domain.Err(domain.CodeNotFound, "会话不存在。")
			}
			return domain.ChatStartResult{}, err
		}
		if productID != "" && productID != sp {
			return domain.ChatStartResult{}, domain.Err(domain.CodeConflict, "一个会话只能绑定一个产品。切换产品会开启新会话，旧引用不会迁移。")
		}
		productID = sp
		req.ProductID = sp
		req.SessionID = sessionID
	} else if productID == "" {
		return domain.ChatStartResult{}, domain.Err(domain.CodeInvalid, "请先选择产品。")
	}
	p, err := s.products.Get(ctx, productID)
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return domain.ChatStartResult{}, ae
		}
		return domain.ChatStartResult{}, domain.ErrWrap(domain.CodeInvalid, "无法读取产品档案。", err)
	}
	snap := productSnapshotFromProduct(p)
	if iter != nil {
		iter.CurrentProductRevision = snap.Revision
		iter.ProductChanged = iter.PreviousProductRevision > 0 && iter.PreviousProductRevision != snap.Revision
		iter.DirectionLabel = domain.IterationDirectionLabel(req.Direction)
	}
	factsJSON, _ := json.Marshal(snap)
	briefJSON, _ := json.Marshal(req.Brief)
	now := chatNow()
	turnID := uuid.NewString()
	createdSession := false
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		if sessionID == "" {
			sessionID = uuid.NewString()
			createdSession = true
			title := deriveSessionTitle(req.Message, snap.Name)
			if _, err := tx.ExecContext(ctx, `INSERT INTO sessions(id,title,product_id,created_at,updated_at) VALUES(?,?,?,?,?)`, sessionID, title, productID, now, now); err != nil {
				return err
			}
		}
		var active int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM turns WHERE session_id=? AND state IN ('queued','streaming')`, sessionID).Scan(&active); err != nil {
			return err
		}
		if active > 0 {
			return domain.Err(domain.CodeConflict, "当前会话正在生成，请先取消或等待完成。")
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO turns(id,session_id,user_text,product_revision,facts_snapshot,brief_json,effective_scope,scope_requested,count_requested,strength_requested,strength_used,mode,state,error,error_code,retryable,model,parent_version_id,iteration_direction,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,'',?,'queued','','',0,'',?,?,?,?)`, turnID, sessionID, req.Message, snap.Revision, string(factsJSON), string(briefJSON), req.Scope, req.Scope, req.Count, req.Strength, req.Mode, req.ParentVersionID, req.Direction, now, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO messages(id,session_id,turn_id,role,content,state,created_at) VALUES(?,?,?,'user',?,'succeeded',?)`, uuid.NewString(), sessionID, turnID, req.Message, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE sessions SET updated_at=? WHERE id=?`, now, sessionID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return domain.ChatStartResult{}, ae
		}
		return domain.ChatStartResult{}, domain.ErrWrap(domain.CodeInternal, "创建对话轮次失败。", err)
	}
	if createdSession {
		req.SessionID = sessionID
		req.ProductID = productID
	}
	prep := turnPrep{TurnID: turnID, SessionID: sessionID, Req: req, Snapshot: snap, Iteration: iter}
	turnCtx, cancel := context.WithCancel(s.rootCtx)
	s.mu.Lock()
	if s.closing.Load() {
		s.mu.Unlock()
		cancel()
		return domain.ChatStartResult{}, domain.Err(domain.CodeCancelled, "应用正在关闭，无法开始生成。")
	}
	s.active[turnID] = cancel
	s.mu.Unlock()
	s.wg.Add(1)
	go s.runTurn(turnCtx, prep, cancel)
	return domain.ChatStartResult{TurnID: turnID, SessionID: sessionID}, nil
}

func deriveSessionTitle(message, productName string) string {
	t := cleanOneLine(message, 26)
	if t == "" {
		t = productName + " · 新创意"
	}
	return t
}

func (s *Service) CancelTurn(ctx context.Context, turnID string) error {
	var state string
	if err := s.db.QueryRowContext(ctx, `SELECT state FROM turns WHERE id=?`, turnID).Scan(&state); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Err(domain.CodeNotFound, "对话轮次不存在。")
		}
		return err
	}
	if state != "queued" && state != "streaming" {
		return nil
	}
	s.mu.Lock()
	cancel := s.active[turnID]
	s.mu.Unlock()
	if cancel != nil {
		cancel()
		return nil
	}
	_, err := s.db.ExecContext(ctx, `UPDATE turns SET state='cancelled',error='已取消生成。',error_code='CANCELLED',retryable=1,updated_at=? WHERE id=? AND state IN ('queued','streaming')`, chatNow(), turnID)
	return err
}

func (s *Service) RetryTurn(ctx context.Context, turnID string) (domain.ChatStartResult, error) {
	var sid, msg, briefJSON, scopeReq, strengthReq, mode, parentVersion, direction string
	var countReq int
	err := s.db.QueryRowContext(ctx, `SELECT session_id,user_text,brief_json,scope_requested,strength_requested,count_requested,mode,COALESCE(parent_version_id,''),COALESCE(iteration_direction,'') FROM turns WHERE id=?`, turnID).Scan(&sid, &msg, &briefJSON, &scopeReq, &strengthReq, &countReq, &mode, &parentVersion, &direction)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ChatStartResult{}, domain.Err(domain.CodeNotFound, "对话轮次不存在。")
	}
	if err != nil {
		return domain.ChatStartResult{}, err
	}
	var brief domain.CreativeBrief
	_ = json.Unmarshal([]byte(briefJSON), &brief)
	return s.StartChat(ctx, domain.ChatRequest{SessionID: sid, Message: msg, Mode: mode, Scope: scopeReq, Strength: strengthReq, Count: countReq, Brief: brief, ParentVersionID: parentVersion, Direction: direction})
}

func (s *Service) emitState(turnID, sessionID, state, message string) {
	s.emit("chat:state", map[string]any{"turnId": turnID, "sessionId": sessionID, "state": state, "message": message})
}

func (s *Service) setTurnStreaming(turnID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := s.db.ExecContext(ctx, `UPDATE turns SET state='streaming',updated_at=? WHERE id=? AND state='queued'`, chatNow(), turnID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errors.New("turn is no longer queued")
	}
	return nil
}

func (s *Service) settleTurnState(turnID, state, code, message string, retryable bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r := 0
	if retryable {
		r = 1
	}
	msg := cleanOneLine(message, 500)
	_, _ = s.db.ExecContext(ctx, `UPDATE turns SET state=?,error=?,error_code=?,retryable=?,updated_at=? WHERE id=? AND state IN ('queued','streaming')`, state, msg, code, r, chatNow(), turnID)
}

func turnError(err error) (code, message string, retryable bool) {
	if err == nil {
		return domain.CodeInternal, "生成失败。", true
	}
	var ae *domain.AppError
	if errors.As(err, &ae) {
		return ae.Code, ae.Message, ae.Retryable
	}
	var he *model.HTTPError
	if errors.As(err, &he) {
		switch he.Code {
		case model.ErrCodeUnauthorized:
			return domain.CodeUnauthorized, "对话模型鉴权失败，请前往系统设置更新 API 密钥。", false
		case model.ErrCodeRateLimited:
			return domain.CodeRateLimited, "对话模型请求被限流，请稍后重试。", true
		case model.ErrCodeTimeout:
			return domain.CodeTimeout, "对话模型响应超时，可重试。", true
		case model.ErrCodeCancelled:
			return domain.CodeCancelled, "生成已取消。", true
		case model.ErrCodeNetwork:
			return domain.CodeOffline, "无法连接对话模型，请检查网络或服务地址。", true
		case model.ErrCodeBadResponse:
			return "BAD_RESPONSE", "模型响应无法解析或格式无效。", true
		case model.ErrCodeServer:
			return "SERVER_ERROR", "模型服务暂时异常，可稍后重试。", true
		default:
			return "MODEL_ERROR", he.Message, false
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return domain.CodeTimeout, "生成超时，可重试。", true
	}
	return domain.CodeInternal, "生成失败，请稍后重试。", true
}

func (s *Service) failTurn(prep turnPrep, err error, forceCode, forceMsg string, retryable bool) {
	code, msg, retry := turnError(err)
	if forceCode != "" {
		code, msg, retry = forceCode, forceMsg, retryable
	}
	s.settleTurnState(prep.TurnID, "failed", code, msg, retry)
	s.emitState(prep.TurnID, prep.SessionID, "failed", msg)
}

func (s *Service) loadExactEvidence(ctx context.Context, hits []domain.SearchHit) []evidenceItem {
	var out []evidenceItem
	n := 0
	for _, h := range hits {
		if h.SourceKind != "case" {
			continue
		}
		var quote, chunkHash string
		var start, end int
		err := s.db.QueryRowContext(ctx, `SELECT ch.text,ch.chunk_hash,ch.start_rune,ch.end_rune FROM chunks ch JOIN cases c ON c.id=ch.case_id AND c.deleted_at IS NULL AND c.current_revision=ch.case_revision WHERE ch.id=? AND ch.case_id=? AND ch.case_revision=?`, h.ChunkID, h.SourceID, h.Revision).Scan(&quote, &chunkHash, &start, &end)
		if err != nil || strings.TrimSpace(quote) == "" || sha256HexText(quote) != chunkHash {
			continue
		}
		n++
		out = append(out, evidenceItem{PromptID: fmt.Sprintf("E%d", n), Hit: h, Quote: quote, ExcerptHash: chunkHash, SourceRole: "auto"})
	}
	return out
}

func (s *Service) planTurn(ctx context.Context, prep turnPrep) (turnPlan, error) {
	req := prep.Req
	pl := turnPlan{Query: strings.TrimSpace(req.Message + " " + req.Brief.Notes + " " + strings.Join(req.Brief.Restrictions, " "))}
	if prep.Iteration != nil {
		o := prep.Iteration.ParentOutline
		pl.Query = strings.TrimSpace(pl.Query + " " + o.Title + " " + o.Hook + " " + o.Development + " " + o.Ending + " " + strings.Join(o.Tags, " "))
	}
	scope := req.Scope
	if scope == "smart" {
		scope = "current"
	}
	pl.ScopeUsed = scope
	ev := make([]evidenceItem, 0, 8)
	seen := map[string]bool{}
	pins, err := s.GetPins(ctx, prep.SessionID)
	if err != nil {
		return pl, err
	}
	for _, pin := range pins {
		h, perr := s.resolvePinHit(ctx, pin, scope, prep.Snapshot.ID)
		if perr != nil {
			return pl, perr
		}
		key := h.SourceKind + "|" + h.SourceID
		if seen[key] {
			continue
		}
		i, ok := evidenceFromHit(ctx, s.db.DB, h)
		if !ok {
			return pl, domain.Err(domain.CodeConflict, "指定参考的证据当前不可读，请重新指定或移除。 ")
		}
		i.PromptID = fmt.Sprintf("E%d", len(ev)+1)
		i.SourceRole = "manual"
		i.Pinned = true
		ev = append(ev, i)
		seen[key] = true
	}
	if prep.Iteration != nil {
		base, berr := s.GetVersion(ctx, prep.Iteration.BaseVersionID)
		if berr == nil {
			for _, pe := range base.Evidence {
				if len(ev) >= 8 {
					break
				}
				key := pe.EvidenceType + "|" + pe.SourceID
				if seen[key] {
					continue
				}
				h := domain.SearchHit{SourceKind: pe.EvidenceType, SourceID: pe.SourceID, Revision: pe.Revision, ChunkID: pe.ChunkID, Title: pe.SourceTitle, SourceURL: pe.SourceURL}
				i, ok := evidenceFromHit(ctx, s.db.DB, h)
				if !ok {
					continue
				}
				i.PromptID = fmt.Sprintf("E%d", len(ev)+1)
				i.SourceRole = "auto"
				ev = append(ev, i)
				seen[key] = true
			}
		}
	}
	pl.Evidence = ev
	if len(ev) < agentMaxEvidence && req.Mode == "smart" {
		if n := s.agentRetrieve(ctx, prep, &pl, seen); n > 0 {
			s.emitState(prep.TurnID, prep.SessionID, "streaming", "")
		}
		ev = pl.Evidence
		if ctx.Err() != nil {
			return pl, ctx.Err()
		}
	}
	if len(ev) < 8 {
		f := domain.SearchFilter{Scope: scope}
		if scope == "current" || scope == "similar" {
			f.ProductID = prep.Snapshot.ID
		}
		resp, serr := s.search.Search(ctx, domain.SearchRequest{Query: pl.Query, Filter: f, Limit: 8 - len(ev)})
		if serr != nil {
			return pl, serr
		}
		for _, h := range resp.Hits {
			if len(ev) >= 8 {
				break
			}
			key := h.SourceKind + "|" + h.SourceID
			if seen[key] {
				continue
			}
			i, ok := evidenceFromHit(ctx, s.db.DB, h)
			if !ok {
				continue
			}
			i.PromptID = fmt.Sprintf("E%d", len(ev)+1)
			i.SourceRole = "auto"
			ev = append(ev, i)
			seen[key] = true
		}
	}
	if len(ev) < 8 {
		for _, h := range s.wikiCandidates(ctx, pl.Query, scope, prep.Snapshot.ID, 8-len(ev)) {
			key := "wiki|" + h.SourceID
			if seen[key] {
				continue
			}
			i, ok := evidenceFromHit(ctx, s.db.DB, h)
			if !ok {
				continue
			}
			i.PromptID = fmt.Sprintf("E%d", len(ev)+1)
			i.SourceRole = "auto"
			ev = append(ev, i)
			seen[key] = true
			if len(ev) >= 8 {
				break
			}
		}
	}
	pl.Evidence = ev
	if req.Strength == "smart" {
		if len(pl.Evidence) > 0 {
			pl.StrengthUsed = "recombine"
		} else {
			pl.StrengthUsed = "breakthrough"
		}
	} else {
		pl.StrengthUsed = req.Strength
	}
	return pl, nil
}

func (s *Service) saveTurnPlan(ctx context.Context, turnID string, pl turnPlan) error {
	_, err := s.db.ExecContext(ctx, `UPDATE turns SET effective_scope=?,strength_used=?,updated_at=? WHERE id=? AND state='streaming'`, pl.ScopeUsed, pl.StrengthUsed, chatNow(), turnID)
	return err
}

type commitOutcome struct{ versions int }

// runTurn is the asynchronous creative pipeline. It never writes a formal version
// for an incomplete, cancelled, invalid or unvalidated model response.
func (s *Service) runTurn(ctx context.Context, prep turnPrep, cancel context.CancelFunc) {
	defer s.wg.Done()
	defer func() { cancel(); s.mu.Lock(); delete(s.active, prep.TurnID); s.mu.Unlock() }()
	if err := s.setTurnStreaming(prep.TurnID); err != nil {
		s.emitState(prep.TurnID, prep.SessionID, "interrupted", "轮次已不是可生成状态。")
		return
	}
	s.emitState(prep.TurnID, prep.SessionID, "streaming", "")

	if ctx.Err() != nil {
		s.handleCanceled(prep)
		return
	}
	pl, err := s.planTurn(ctx, prep)
	if err != nil {
		if ctx.Err() != nil {
			s.handleCanceled(prep)
			return
		}
		s.failTurn(prep, err, "", "", false)
		return
	}
	if ctx.Err() != nil {
		s.handleCanceled(prep)
		return
	}
	if err := s.saveTurnPlan(ctx, prep.TurnID, pl); err != nil {
		s.failTurn(prep, err, "", "", true)
		return
	}

	profile, key, err := s.models.Resolve(ctx, domain.RoleChat)
	if err != nil {
		s.failTurn(prep, err, "", "", false)
		return
	}
	client := model.NewClient(profile.BaseURL, key, profile.Model)
	history := historyForPrompt(ctx, s.db.DB, prep.SessionID, prep.TurnID)
	messages := buildMessages(prep.Snapshot, prep.Req, pl.ScopeUsed, pl.StrengthUsed, pl.Evidence, history)
	messages = applyIterationContext(messages, prep.Iteration, prep.Req)
	temp := 0.45
	var streamed strings.Builder
	lastEmit := time.Time{}
	res, err := client.ChatStream(ctx, model.ChatRequest{Messages: messages, Temperature: &temp, MaxTokens: 3000}, func(d model.StreamDelta) error {
		if d.Content == "" {
			return nil
		}
		streamed.WriteString(d.Content)
		if time.Since(lastEmit) >= 40*time.Millisecond {
			lastEmit = time.Now()
			s.emit("chat:delta", map[string]any{"turnId": prep.TurnID, "sessionId": prep.SessionID, "delta": d.Content, "length": utf8.RuneCountInString(streamed.String())})
		}
		return nil
	})
	if err != nil {
		if ctx.Err() != nil {
			s.handleCanceled(prep)
			return
		}
		s.failTurn(prep, err, "", "", true)
		return
	}
	if ctx.Err() != nil {
		s.handleCanceled(prep)
		return
	}
	raw := res.Content
	if strings.TrimSpace(raw) == "" {
		raw = streamed.String()
	}
	batch, pErr := parseBatchJSON(raw)
	var vErrs []string
	if pErr != nil {
		vErrs = []string{"JSON 无法解析：" + pErr.Error()}
	} else {
		vErrs = validateBatch(&batch, prep.Req, prep.Snapshot, pl.Evidence)
	}
	if len(vErrs) > 0 {
		s.emitState(prep.TurnID, prep.SessionID, "streaming", "正在修正结构或证据引用…")
		repair := []model.ChatMessage{{Role: "system", Content: "请只输出符合要求的 JSON 对象。"}, {Role: "user", Content: "原任务如下：\n" + messages[1].Content.(string)}, {Role: "assistant", Content: raw}, {Role: "user", Content: "上一条输出未通过校验：\n- " + strings.Join(vErrs, "\n- ") + "\n请输出完整且修正后的 JSON，只输出 JSON 对象，不要 Markdown，不要解释。"}}
		low := 0.1
		rres, rerr := client.Chat(ctx, model.ChatRequest{Messages: repair, Temperature: &low, MaxTokens: 3000})
		if rerr != nil {
			if ctx.Err() != nil {
				s.handleCanceled(prep)
				return
			}
			s.failTurn(prep, rerr, "", "", true)
			return
		}
		raw = rres.Content
		batch, pErr = parseBatchJSON(raw)
		if pErr != nil {
			vErrs = []string{"JSON 无法解析：" + pErr.Error()}
		} else {
			vErrs = validateBatch(&batch, prep.Req, prep.Snapshot, pl.Evidence)
		}
		if len(vErrs) > 0 {
			s.failTurn(prep, nil, "INVALID_MODEL_OUTPUT", "模型输出未通过结构、证据或事实校验（已尝试修复一次）："+strings.Join(vErrs, "；"), true)
			return
		}
	}
	if ctx.Err() != nil {
		s.handleCanceled(prep)
		return
	}

	if err := s.commitSuccess(prep, pl, batch, profile); err != nil {
		if errors.Is(err, errTurnNotActive) {
			s.emitState(prep.TurnID, prep.SessionID, "cancelled", "生成已取消，未写入版本。")
			return
		}
		s.failTurn(prep, err, "", "", true)
		return
	}
	s.emitState(prep.TurnID, prep.SessionID, "succeeded", "")
}

func (s *Service) handleCanceled(prep turnPrep) {
	if s.closing.Load() {
		s.settleTurnState(prep.TurnID, "interrupted", "INTERRUPTED", "应用关闭时生成中断，未完成内容未写入正式版本。", true)
		s.emitState(prep.TurnID, prep.SessionID, "interrupted", "应用关闭时生成中断。")
	} else {
		s.settleTurnState(prep.TurnID, "cancelled", "CANCELLED", "已取消生成，未写入正式版本。", true)
		s.emitState(prep.TurnID, prep.SessionID, "cancelled", "已取消生成。")
	}
}

var errTurnNotActive = errors.New("turn is no longer streaming")

func (s *Service) commitSuccess(prep turnPrep, pl turnPlan, batch batchOutput, profile domain.ModelProfile) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	now := chatNow()
	evByPrompt := evidencePromptMap(pl.Evidence)
	modelLabel := profile.DisplayName + " · " + profile.Model
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		var state string
		if err := tx.QueryRowContext(ctx, `SELECT state FROM turns WHERE id=?`, prep.TurnID).Scan(&state); err != nil {
			return err
		}
		if state != "streaming" {
			return errTurnNotActive
		}
		reply := strings.TrimSpace(batch.Reply)
		if reply == "" {
			reply = "已生成创意大纲。"
		}
		if prep.Iteration != nil && prep.Iteration.ProductChanged {
			reply = "产品档案已从 v" + intText(prep.Iteration.PreviousProductRevision) + " 更新到 v" + intText(prep.Iteration.CurrentProductRevision) + "；本版已按当前卖点与禁用说法复核。" + reply
		}
		if utf8.RuneCountInString(reply) > 1200 {
			reply = string([]rune(reply)[:1200])
		}
		if _, err := tx.ExecContext(ctx, `UPDATE turns SET state='succeeded',strength_used=?,effective_scope=?,model=?,error='',error_code='',retryable=0,updated_at=? WHERE id=? AND state='streaming'`, pl.StrengthUsed, pl.ScopeUsed, modelLabel, now, prep.TurnID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO messages(id,session_id,turn_id,role,content,state,created_at) VALUES(?,?,?,'assistant',?,'succeeded',?)`, uuid.NewString(), prep.SessionID, prep.TurnID, reply, now); err != nil {
			return err
		}
		usedPrompt := map[string]bool{}
		for i, outline := range batch.Creatives {
			if prep.Iteration != nil && i > 0 {
				break
			}
			cid := uuid.NewString()
			vid := uuid.NewString()
			parentID := ""
			versionNo := 1
			userInstruction := prep.Req.Message
			if prep.Iteration != nil {
				cid = prep.Iteration.BaseCreativeID
				parentID = prep.Iteration.BaseVersionID
				versionNo = prep.Iteration.BaseVersionNo + 1
				userInstruction = "[" + domain.IterationDirectionLabel(prep.Req.Direction) + "] " + prep.Req.Message
			} else {
				if _, err := tx.ExecContext(ctx, `INSERT INTO creatives(id,product_id,session_id,created_at,updated_at) VALUES(?,?,?,?,?)`, cid, prep.Snapshot.ID, prep.SessionID, now, now); err != nil {
					return err
				}
			}
			mappedEvidenceIDs := []string{}
			for _, pid := range outline.EvidenceIDs {
				ev, ok := evByPrompt[pid]
				if !ok {
					continue
				}
				usedPrompt[pid] = true
				eid := uuid.NewString()
				mappedEvidenceIDs = append(mappedEvidenceIDs, eid)
				if _, err := tx.ExecContext(ctx, `INSERT INTO evidence_refs(id,owner_kind,owner_id,evidence_type,source_id,revision,chunk_id,excerpt_hash,source_role,field,purpose,start_rune,end_rune,quote,source_title,source_url,created_at) VALUES(?,'creative_version',?,?,?,?,?,?,?,'evidenceIds','创作参考',?,?,?,?,?,?)`, eid, vid, ev.Hit.SourceKind, ev.Hit.SourceID, ev.Hit.Revision, ev.Hit.ChunkID, ev.ExcerptHash, ev.SourceRole, ev.Hit.StartRune, ev.Hit.EndRune, ev.Quote, ev.Hit.Title, ev.Hit.SourceURL, now); err != nil {
					return err
				}
			}
			outline.EvidenceIDs = mappedEvidenceIDs
			outlineJSON, err := json.Marshal(outline)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO creative_versions(id,creative_id,parent_version_id,version_no,turn_id,product_id,session_id,outline_json,user_instruction,model,status,saved,saved_at,created_at) VALUES(?,?,NULLIF(?,''),?,?,?,?,?,?,?,'succeeded',0,'',?)`, vid, cid, parentID, versionNo, prep.TurnID, prep.Snapshot.ID, prep.SessionID, string(outlineJSON), userInstruction, modelLabel, now); err != nil {
				return err
			}
			if prep.Iteration != nil {
				if _, err := tx.ExecContext(ctx, `UPDATE creatives SET updated_at=? WHERE id=?`, now, cid); err != nil {
					return err
				}
			}
		}
		for _, ev := range pl.Evidence {
			used := usedPrompt[ev.PromptID]
			unused := ""
			if !used {
				unused = "模型未在大纲中采用"
			}
			pinned := 0
			if ev.Pinned {
				pinned = 1
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO turn_references(id,turn_id,source_kind,source_id,revision,title_snapshot,pinned,supplied,source_role,quote,chunk_id,excerpt_hash,start_rune,end_rune,unused_reason,created_at) VALUES(?,?,?,?,?,?,?,1,?,?,?,?,?,?,?,?)`, uuid.NewString(), prep.TurnID, ev.Hit.SourceKind, ev.Hit.SourceID, ev.Hit.Revision, ev.Hit.Title, pinned, ev.SourceRole, ev.Quote, ev.Hit.ChunkID, ev.ExcerptHash, ev.Hit.StartRune, ev.Hit.EndRune, unused, now); err != nil {
				return err
			}
		}
		if batch.Reply == "" {
			_ = reply
		}
		title := batch.Creatives[0].Title
		if utf8.RuneCountInString(title) > 50 {
			title = string([]rune(title)[:50])
		}
		var succeededCount int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM turns WHERE session_id=? AND state='succeeded'`, prep.SessionID).Scan(&succeededCount); err != nil {
			return err
		}
		if succeededCount == 1 {
			if _, err := tx.ExecContext(ctx, `UPDATE sessions SET title=?,updated_at=? WHERE id=?`, title, now, prep.SessionID); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `UPDATE sessions SET updated_at=? WHERE id=?`, now, prep.SessionID); err != nil {
				return err
			}
		}
		return nil
	})
}
