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

type fakeFlowClient struct {
	getFn func(ctx context.Context, studioTaskID string) (*flow.TaskInfo, error)
}

func (f *fakeFlowClient) Submit(context.Context, string, []byte) (string, error) {
	panic("not used")
}

func (f *fakeFlowClient) Get(ctx context.Context, studioTaskID string) (*flow.TaskInfo, error) {
	return f.getFn(ctx, studioTaskID)
}

func (f *fakeFlowClient) Cancel(context.Context, string) error {
	panic("not used")
}

func (f *fakeFlowClient) Close() error { return nil }

func newTestServer(getFn func(ctx context.Context, studioTaskID string) (*flow.TaskInfo, error)) *Server {
	return NewServer(Deps{GetStudioTask: artifactapp.NewGetStudioTaskHandler(&fakeFlowClient{getFn: getFn})})
}

func TestGetStudioTask(t *testing.T) {
	want := &flow.TaskInfo{ID: "flow-id", State: flow.TaskStateDone}
	var gotID string

	s := newTestServer(func(_ context.Context, studioTaskID string) (*flow.TaskInfo, error) {
		gotID = studioTaskID
		return want, nil
	})

	resp, err := s.GetStudioTask(context.Background(), &studiotaskv1.GetStudioTaskRequest{Id: "flow-id"})

	assert.NoError(t, err)
	assert.Equal(t, "flow-id", gotID)
	assert.Equal(t, "flow-id", resp.GetTask().GetId())
	assert.Equal(t, studiotaskv1.StudioTask_STATE_DONE, resp.GetTask().GetState())
}

func TestGetStudioTask_Error(t *testing.T) {
	wantErr := errors.ErrNoRecord.Msg("studio task not found")
	s := newTestServer(func(context.Context, string) (*flow.TaskInfo, error) {
		return nil, wantErr
	})

	resp, err := s.GetStudioTask(context.Background(), &studiotaskv1.GetStudioTaskRequest{Id: "missing"})

	assert.Nil(t, resp)
	assert.ErrorIs(t, err, wantErr)
}
