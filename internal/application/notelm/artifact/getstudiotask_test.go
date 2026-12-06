package artifact

import (
	"context"
	"testing"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	artifactentity "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/entity"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func TestGetStudioTaskHandler_Handle(t *testing.T) {
	artifact := &artifactentity.Artifact{FlowTaskId: "flow-id"}
	artifact.Id = valobj.NewId()
	want := &flow.TaskInfo{ID: "flow-id", State: flow.TaskStateRunning}
	var gotArtifactID valobj.Id
	var gotFlowTaskID string

	h := NewGetStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(_ context.Context, id valobj.Id) (*artifactentity.Artifact, error) {
				gotArtifactID = id
				return artifact, nil
			},
		},
		&fakeFlowClient{
			getFn: func(_ context.Context, id string) (*flow.TaskInfo, error) {
				gotFlowTaskID = id
				return want, nil
			},
		},
	)

	got, err := h.Handle(context.Background(), "  "+artifact.Id.String()+"  ")

	assert.NoError(t, err)
	assert.Equal(t, artifact.Id, gotArtifactID)
	assert.Equal(t, "flow-id", gotFlowTaskID)
	assert.Equal(t, artifact.Id.String(), got.ArtifactId)
	assert.Same(t, want, got.Task)
}

func TestGetStudioTaskHandler_Handle_EmptyID(t *testing.T) {
	h := NewGetStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				panic("repo must not be called")
			},
		},
		&fakeFlowClient{
			getFn: func(context.Context, string) (*flow.TaskInfo, error) {
				panic("client must not be called")
			},
		},
	)

	_, err := h.Handle(context.Background(), "   ")

	assert.ErrorIs(t, err, errors.ErrParams)
}

func TestGetStudioTaskHandler_Handle_InvalidID(t *testing.T) {
	h := NewGetStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				panic("repo must not be called")
			},
		},
		&fakeFlowClient{
			getFn: func(context.Context, string) (*flow.TaskInfo, error) {
				panic("client must not be called")
			},
		},
	)

	_, err := h.Handle(context.Background(), "not-a-uuid")

	assert.ErrorIs(t, err, errors.ErrParams)
}

func TestGetStudioTaskHandler_Handle_ArtifactError(t *testing.T) {
	repoErr := errors.ErrNoRecord.Msg("artifact not found")
	h := NewGetStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				return nil, repoErr
			},
		},
		&fakeFlowClient{
			getFn: func(context.Context, string) (*flow.TaskInfo, error) {
				panic("client must not be called")
			},
		},
	)

	_, err := h.Handle(context.Background(), valobj.NewId().String())

	assert.ErrorIs(t, err, repoErr)
}

func TestGetStudioTaskHandler_Handle_NoFlowTaskID(t *testing.T) {
	artifact := &artifactentity.Artifact{}
	artifact.Id = valobj.NewId()

	h := NewGetStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				return artifact, nil
			},
		},
		&fakeFlowClient{
			getFn: func(context.Context, string) (*flow.TaskInfo, error) {
				panic("client must not be called")
			},
		},
	)

	_, err := h.Handle(context.Background(), artifact.Id.String())

	assert.ErrorIs(t, err, errors.ErrNoRecord)
}

func TestGetStudioTaskHandler_Handle_ClientError(t *testing.T) {
	artifact := &artifactentity.Artifact{FlowTaskId: "flow-id"}
	artifact.Id = valobj.NewId()
	clientErr := errors.ErrNoRecord.Msg("studio task not found")

	h := NewGetStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				return artifact, nil
			},
		},
		&fakeFlowClient{
			getFn: func(context.Context, string) (*flow.TaskInfo, error) {
				return nil, clientErr
			},
		},
	)

	_, err := h.Handle(context.Background(), artifact.Id.String())

	assert.ErrorIs(t, err, clientErr)
}
