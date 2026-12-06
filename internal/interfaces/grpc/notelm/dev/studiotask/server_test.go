package studiotask

import (
	"context"
	"testing"

	artifactapp "github.com/gonotelm-lab/gonotelm/internal/application/notelm/artifact"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/stretchr/testify/assert"

	studiotaskv1 "github.com/gonotelm-lab/apis-go-client/apps/notelm/dev/studiotask/v1"
)

type fakeFlowTaskClient struct {
	getFn func(ctx context.Context, flowTaskID string) (*flow.TaskInfo, error)
}

func (f *fakeFlowTaskClient) Submit(context.Context, string, []byte) (string, error) {
	panic("not used")
}

func (f *fakeFlowTaskClient) Get(ctx context.Context, flowTaskID string) (*flow.TaskInfo, error) {
	return f.getFn(ctx, flowTaskID)
}

func (f *fakeFlowTaskClient) Cancel(context.Context, string) error {
	panic("not used")
}

func (f *fakeFlowTaskClient) Close() error { return nil }

func newTestServer(getFn func(ctx context.Context, flowTaskID string) (*flow.TaskInfo, error)) *Server {
	return NewServer(Deps{GetFlowTask: artifactapp.NewGetFlowTaskHandler(&fakeFlowTaskClient{getFn: getFn})})
}

func TestGetFlowTask(t *testing.T) {
	want := &flow.TaskInfo{ID: "flow-id", State: flow.TaskStateDone}
	var gotID string

	s := newTestServer(func(_ context.Context, flowTaskID string) (*flow.TaskInfo, error) {
		gotID = flowTaskID
		return want, nil
	})

	resp, err := s.GetFlowTask(context.Background(), &studiotaskv1.GetFlowTaskRequest{Id: "flow-id"})

	assert.NoError(t, err)
	assert.Equal(t, "flow-id", gotID)
	assert.Equal(t, "flow-id", resp.GetTask().GetId())
	assert.Equal(t, studiotaskv1.FlowTask_STATE_DONE, resp.GetTask().GetState())
}

func TestGetFlowTask_Error(t *testing.T) {
	wantErr := errors.ErrNoRecord.Msg("flow task not found")
	s := newTestServer(func(context.Context, string) (*flow.TaskInfo, error) {
		return nil, wantErr
	})

	resp, err := s.GetFlowTask(context.Background(), &studiotaskv1.GetFlowTaskRequest{Id: "missing"})

	assert.Nil(t, resp)
	assert.ErrorIs(t, err, wantErr)
}
