package artifact

import (
	"context"
	"strings"

	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

// GetFlowTaskHandler 按 flow id 查询任务，供管理面排查 Studio 产物生成。
// flow client 绑定当前 notelm 的 namespace，只能查到本服务提交的任务。
type GetFlowTaskHandler struct {
	flow flow.TaskClient
}

func NewGetFlowTaskHandler(flowc flow.TaskClient) *GetFlowTaskHandler {
	return &GetFlowTaskHandler{flow: flowc}
}

func (h *GetFlowTaskHandler) Handle(ctx context.Context, flowTaskID string) (*flow.TaskInfo, error) {
	flowTaskID = strings.TrimSpace(flowTaskID)
	if flowTaskID == "" {
		return nil, errors.ErrParams.Msg("flow task id is required")
	}

	info, err := h.flow.Get(ctx, flowTaskID)
	if err != nil {
		return nil, errors.WithMessagef(err, "get flow task failed, flow_task_id=%s", flowTaskID)
	}

	return info, nil
}
