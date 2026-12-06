package artifact

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
)

type fakeFlowClient struct {
	getFn    func(ctx context.Context, id string) (*flow.TaskInfo, error)
	cancelFn func(ctx context.Context, id string) error
}

func (f *fakeFlowClient) Submit(context.Context, string, []byte) (string, error) {
	panic("not used")
}

func (f *fakeFlowClient) Get(ctx context.Context, id string) (*flow.TaskInfo, error) {
	return f.getFn(ctx, id)
}

func (f *fakeFlowClient) Cancel(ctx context.Context, id string) error {
	return f.cancelFn(ctx, id)
}

func (f *fakeFlowClient) Close() error { return nil }
