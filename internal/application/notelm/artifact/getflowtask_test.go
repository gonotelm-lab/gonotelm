package artifact

import (
	"context"
	"testing"

	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/stretchr/testify/assert"
)

type fakeFlowTaskClient struct {
	getFn func(ctx context.Context, id string) (*flow.TaskInfo, error)
}

func (f *fakeFlowTaskClient) Submit(
	context.Context, string, []byte,
) (string, error) {
	panic("not used")
}

func (f *fakeFlowTaskClient) Get(ctx context.Context, id string) (*flow.TaskInfo, error) {
	return f.getFn(ctx, id)
}

func (f *fakeFlowTaskClient) Cancel(context.Context, string) error {
	panic("not used")
}

func (f *fakeFlowTaskClient) Close() error { return nil }

func TestGetFlowTaskHandler_Handle(t *testing.T) {
	want := &flow.TaskInfo{ID: "flow-id", State: flow.TaskStateRunning}
	var gotID string

	h := NewGetFlowTaskHandler(&fakeFlowTaskClient{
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

func TestGetFlowTaskHandler_Handle_EmptyID(t *testing.T) {
	h := NewGetFlowTaskHandler(&fakeFlowTaskClient{
		getFn: func(context.Context, string) (*flow.TaskInfo, error) {
			panic("client must not be called")
		},
	})

	_, err := h.Handle(context.Background(), "   ")

	assert.ErrorIs(t, err, errors.ErrParams)
}

func TestGetFlowTaskHandler_Handle_ClientError(t *testing.T) {
	clientErr := errors.ErrNoRecord.Msg("flow task not found")
	h := NewGetFlowTaskHandler(&fakeFlowTaskClient{
		getFn: func(context.Context, string) (*flow.TaskInfo, error) {
			return nil, clientErr
		},
	})

	_, err := h.Handle(context.Background(), "flow-id")

	assert.ErrorIs(t, err, clientErr)
}
