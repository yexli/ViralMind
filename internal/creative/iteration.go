package creative

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"viralmind/internal/domain"
	"viralmind/internal/model"
)

type iterationContext struct {
	BaseVersionID, BaseCreativeID string
	BaseVersionNo                 int
	ParentOutline                 domain.CreativeOutline
	ParentUserInstruction         string
	Direction, DirectionLabel     string
	PreviousProductRevision       int
	CurrentProductRevision        int
	ProductChanged                bool
}

// IterateCreative starts a one-version iteration whose parent is an immutable succeeded version.
// It always reuses the parent's product/session and the current product snapshot facts.
func (s *Service) IterateCreative(ctx context.Context, versionID, direction, instruction string) (domain.ChatStartResult, error) {
	direction = strings.ToLower(strings.TrimSpace(direction))
	instruction = strings.TrimSpace(instruction)
	if !domain.ValidIterationDirection(direction) {
		return domain.ChatStartResult{}, domain.Err(domain.CodeInvalid, "请选择有效的优化方向。")
	}
	if direction == "custom" && instruction == "" {
		return domain.ChatStartResult{}, domain.Err(domain.CodeInvalid, "自定义调整需要填写具体要求。")
	}
	if instruction == "" {
		instruction = domain.IterationDirectionInstruction(direction)
	}
	if strings.TrimSpace(instruction) == "" {
		return domain.ChatStartResult{}, domain.Err(domain.CodeInvalid, "优化要求不能为空。")
	}
	base, err := s.GetVersion(ctx, versionID)
	if err != nil {
		return domain.ChatStartResult{}, err
	}
	if base.Status != "succeeded" {
		return domain.ChatStartResult{}, domain.Err(domain.CodeConflict, "只有已完成的正式版本才能继续优化。")
	}
	var briefJSON, mode string
	var prevRevision int
	if err := s.db.QueryRowContext(ctx, `SELECT brief_json,mode,product_revision FROM turns WHERE id=?`, base.TurnID).Scan(&briefJSON, &mode, &prevRevision); err != nil {
		return domain.ChatStartResult{}, err
	}
	var brief domain.CreativeBrief
	_ = json.Unmarshal([]byte(briefJSON), &brief)
	// Only this direction changes; duration, audience and restrictions are inherited.
	req := domain.ChatRequest{SessionID: base.SessionID, ProductID: base.ProductID, Message: instruction, Mode: mode, Scope: "current", Strength: "recombine", Count: 1, Brief: brief, ParentVersionID: versionID, Direction: direction}
	return s.StartChat(ctx, req)
}

func (s *Service) loadIterationBase(ctx context.Context, versionID string) (*iterationContext, error) {
	var it iterationContext
	var outlineJSON string
	err := s.db.QueryRowContext(ctx, `SELECT v.id,v.creative_id,v.version_no,v.outline_json,v.user_instruction,t.product_revision FROM creative_versions v JOIN turns t ON t.id=v.turn_id WHERE v.id=? AND v.status='succeeded'`, versionID).Scan(&it.BaseVersionID, &it.BaseCreativeID, &it.BaseVersionNo, &outlineJSON, &it.ParentUserInstruction, &it.PreviousProductRevision)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.Err(domain.CodeNotFound, "父版创意不存在或尚未完成。")
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(outlineJSON), &it.ParentOutline); err != nil {
		return nil, err
	}
	return &it, nil
}

func applyIterationContext(messages []model.ChatMessage, it *iterationContext, req domain.ChatRequest) []model.ChatMessage {
	if it == nil || len(messages) < 2 {
		return messages
	}
	it.DirectionLabel = domain.IterationDirectionLabel(req.Direction)
	parent, _ := json.Marshal(it.ParentOutline)
	sys := messages[0].Content.(string) + "\n【本次为创意迭代】只输出 1 条创意（creatives 数组恰好 1 项）。必须保留父版中未被要求修改的设定、时长、限制与已确认事实；不能把改写当作已核实的新事实。引用新证据时只能用本次提供的 ID 与 claimRefs，不要复制父版已失效的证据 ID。\n"
	if it.ProductChanged {
		sys += "产品档案在父版之后已修订（父版修订 v" + intText(it.PreviousProductRevision) + "，当前修订 v" + intText(it.CurrentProductRevision) + "）；请按当前已确认卖点与禁用说法重新复核，降低不确定处的断言。\n"
	}
	user := messages[1].Content.(string) + "\n\n【父版创意（不可变，仅作为迭代起点）】\n" + string(parent) + "\n【本轮优化方向】" + it.DirectionLabel + "\n【具体优化要求】" + req.Message
	return []model.ChatMessage{{Role: "system", Content: sys}, {Role: "user", Content: user}}
}

func intText(n int) string {
	if n <= 0 {
		return "0"
	}
	b := [20]byte{}
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
