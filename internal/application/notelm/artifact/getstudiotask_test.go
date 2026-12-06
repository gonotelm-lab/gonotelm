package artifact

import (
	"context"
	"testing"

	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/stretchr/testify/assert"
)

type fakeFlowClient struct {
	getFn    func(ctx context.Context, id string) (*flow.TaskInfo, error)
	cancelFn func(ctx context.Context, id string) error
}

func (f *fakeFlowClient) Submit(
	context.Context, string, []byte,
) (string, error) {
	panic("not used")
}

func (f *fakeFlowClient) Get(ctx context.Context, id string) (*flow.TaskInfo, error) {
	return f.getFn(ctx, id)
}

func (f *fakeFlowClient) Cancel(ctx context.Context, id string) error {
	return f.cancelFn(ctx, id)
}

func (f *fakeFlowClient) Close() error { return nil }

func TestGetStudioTaskHandler_Handle(t *testing.T) {
	want := &flow.TaskInfo{ID: "flow-id", State: flow.TaskStateRunning}
	var gotID string

	h := NewGetStudioTaskHandler(&fakeFlowClient{
		getFn: func(_ context.Context, id string) (*flow.TaskInfo, error) {
			gotID = id
			return want, nil
		},
	})

	got, err := h.Handle(context.Background(), "  flow-id  ")

	assert.NoError(t, err)
	assert.Equal(t, "flow-id", gotID)
	assert.Same(t, want, got)
}

func TestGetStudioTaskHandler_Handle_EmptyID(t *testing.T) {
	h := NewGetStudioTaskHandler(&fakeFlowClient{
		getFn: func(context.Context, string) (*flow.TaskInfo, error) {
			panic("client must not be called")
		},
	})

	_, err := h.Handle(context.Background(), "   ")

	assert.ErrorIs(t, err, errors.ErrParams)
}

func TestGetStudioTaskHandler_Handle_ClientError(t *testing.T) {
	clientErr := errors.ErrNoRecord.Msg("studio task not found")
	h := NewGetStudioTaskHandler(&fakeFlowClient{
		getFn: func(context.Context, string) (*flow.TaskInfo, error) {
			return nil, clientErr
		},
	})

	_, err := h.Handle(context.Background(), "flow-id")

	assert.ErrorIs(t, err, clientErr)
}
