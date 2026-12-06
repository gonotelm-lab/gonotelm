package artifact

import (
	"context"
	"strings"

	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

// CancelStudioTaskHandler 取消 Studio 产物生成任务，供管理面干预。
// 底层走 flow client；flow client 绑定当前 notelm 的 namespace，只能取消本服务提交的任务。
type CancelStudioTaskHandler struct {
	flow flow.TaskClient
}

func NewCancelStudioTaskHandler(flowc flow.TaskClient) *CancelStudioTaskHandler {
	return &CancelStudioTaskHandler{flow: flowc}
}

func (h *CancelStudioTaskHandler) Handle(ctx context.Context, studioTaskID string) error {
	studioTaskID = strings.TrimSpace(studioTaskID)
	if studioTaskID == "" {
		return errors.ErrParams.Msg("studio task id is required")
	}

	if err := h.flow.Cancel(ctx, studioTaskID); err != nil {
		return errors.WithMessagef(err, "cancel studio task failed, task_id=%s", studioTaskID)
	}

	return nil
}
