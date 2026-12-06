package artifact

import (
	"context"
	"strings"

	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

// GetStudioTaskHandler 按 studio task id 查询任务，供管理面排查 Studio 产物生成。
// 底层走 flow client；flow client 绑定当前 notelm 的 namespace，只能查到本服务提交的任务。
type GetStudioTaskHandler struct {
	flow flow.TaskClient
}

func NewGetStudioTaskHandler(flowc flow.TaskClient) *GetStudioTaskHandler {
	return &GetStudioTaskHandler{flow: flowc}
}

func (h *GetStudioTaskHandler) Handle(ctx context.Context, studioTaskID string) (*flow.TaskInfo, error) {
	studioTaskID = strings.TrimSpace(studioTaskID)
	if studioTaskID == "" {
		return nil, errors.ErrParams.Msg("studio task id is required")
	}

	info, err := h.flow.Get(ctx, studioTaskID)
	if err != nil {
		return nil, errors.WithMessagef(err, "get studio task failed, task_id=%s", studioTaskID)
	}

	return info, nil
}
