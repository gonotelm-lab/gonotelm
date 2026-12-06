package studiotask

import (
	"context"
	"testing"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	artifactentity "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/entity"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/stretchr/testify/assert"

	studiotaskv1 "github.com/gonotelm-lab/apis-go-client/apps/notelm/dev/studiotask/v1"
)

type fakeFlowClient struct {
	getFn    func(ctx context.Context, flowTaskID string) (*flow.TaskInfo, error)
	cancelFn func(ctx context.Context, flowTaskID string) error
}

func (f *fakeFlowClient) Submit(context.Context, string, []byte) (string, error) {
	panic("not used")
}

func (f *fakeFlowClient) Get(ctx context.Context, flowTaskID string) (*flow.TaskInfo, error) {
	return f.getFn(ctx, flowTaskID)
}

func (f *fakeFlowClient) Cancel(ctx context.Context, flowTaskID string) error {
	return f.cancelFn(ctx, flowTaskID)
}

func (f *fakeFlowClient) Close() error { return nil }

func newTestServer(
	artifact *artifactentity.Artifact,
	getFn func(ctx context.Context, flowTaskID string) (*flow.TaskInfo, error),
) *Server {
	return NewServer(Deps{
		ArtifactRepo: &fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				return artifact, nil
			},
		},
		FlowClient: &fakeFlowClient{getFn: getFn},
	})
}

func newCancelTestServer(
	artifact *artifactentity.Artifact,
	cancelFn func(ctx context.Context, flowTaskID string) error,
) *Server {
	return NewServer(Deps{
		ArtifactRepo: &fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				return artifact, nil
			},
		},
		FlowClient: &fakeFlowClient{cancelFn: cancelFn},
	})
}

func TestGetStudioTask(t *testing.T) {
	artifact := &artifactentity.Artifact{FlowTaskId: "flow-id"}
	artifact.Id = valobj.NewId()
	want := &flow.TaskInfo{ID: "flow-id", State: flow.TaskStateDone}

	s := newTestServer(artifact, func(_ context.Context, flowTaskID string) (*flow.TaskInfo, error) {
		assert.Equal(t, "flow-id", flowTaskID)
		return want, nil
	})

	resp, err := s.GetStudioTask(context.Background(), &studiotaskv1.GetStudioTaskRequest{
		Id: artifact.Id.String(),
	})

	assert.NoError(t, err)
	assert.Equal(t, artifact.Id.String(), resp.GetTask().GetId())
	assert.Equal(t, "flow-id", resp.GetTask().GetFlowTaskId())
	assert.Equal(t, studiotaskv1.StudioTask_STATE_DONE, resp.GetTask().GetState())
}

func TestGetStudioTask_Error(t *testing.T) {
	artifact := &artifactentity.Artifact{FlowTaskId: "flow-id"}
	artifact.Id = valobj.NewId()
	wantErr := errors.ErrNoRecord.Msg("studio task not found")

	s := newTestServer(artifact, func(context.Context, string) (*flow.TaskInfo, error) {
		return nil, wantErr
	})

	resp, err := s.GetStudioTask(context.Background(), &studiotaskv1.GetStudioTaskRequest{
		Id: artifact.Id.String(),
	})

	assert.Nil(t, resp)
	assert.ErrorIs(t, err, wantErr)
}

func TestCancelStudioTask(t *testing.T) {
	artifact := &artifactentity.Artifact{FlowTaskId: "flow-id"}
	artifact.Id = valobj.NewId()
	var gotFlowTaskID string

	s := newCancelTestServer(artifact, func(_ context.Context, flowTaskID string) error {
		gotFlowTaskID = flowTaskID
		return nil
	})

	resp, err := s.CancelStudioTask(context.Background(), &studiotaskv1.CancelStudioTaskRequest{
		Id: artifact.Id.String(),
	})

	assert.NoError(t, err)
	assert.Equal(t, "flow-id", gotFlowTaskID)
	assert.NotNil(t, resp)
}

func TestCancelStudioTask_Error(t *testing.T) {
	artifact := &artifactentity.Artifact{FlowTaskId: "flow-id"}
	artifact.Id = valobj.NewId()
	wantErr := errors.ErrNoRecord.Msg("studio task not found")

	s := newCancelTestServer(artifact, func(context.Context, string) error {
		return wantErr
	})

	resp, err := s.CancelStudioTask(context.Background(), &studiotaskv1.CancelStudioTaskRequest{
		Id: artifact.Id.String(),
	})

	assert.Nil(t, resp)
	assert.ErrorIs(t, err, wantErr)
}
