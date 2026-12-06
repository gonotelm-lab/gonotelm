package artifact

import (
	"context"
	"testing"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	artifactentity "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/entity"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func TestCancelStudioTaskHandler_Handle(t *testing.T) {
	artifact := &artifactentity.Artifact{FlowTaskId: "flow-id"}
	artifact.Id = valobj.NewId()
	var gotArtifactID valobj.Id
	var gotFlowTaskID string

	h := NewCancelStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(_ context.Context, id valobj.Id) (*artifactentity.Artifact, error) {
				gotArtifactID = id
				return artifact, nil
			},
		},
		&fakeFlowClient{
			cancelFn: func(_ context.Context, id string) error {
				gotFlowTaskID = id
				return nil
			},
		},
	)

	err := h.Handle(context.Background(), "  "+artifact.Id.String()+"  ")

	assert.NoError(t, err)
	assert.Equal(t, artifact.Id, gotArtifactID)
	assert.Equal(t, "flow-id", gotFlowTaskID)
}

func TestCancelStudioTaskHandler_Handle_EmptyID(t *testing.T) {
	h := NewCancelStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				panic("repo must not be called")
			},
		},
		&fakeFlowClient{
			cancelFn: func(context.Context, string) error {
				panic("client must not be called")
			},
		},
	)

	err := h.Handle(context.Background(), "   ")

	assert.ErrorIs(t, err, errors.ErrParams)
}

func TestCancelStudioTaskHandler_Handle_InvalidID(t *testing.T) {
	h := NewCancelStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				panic("repo must not be called")
			},
		},
		&fakeFlowClient{
			cancelFn: func(context.Context, string) error {
				panic("client must not be called")
			},
		},
	)

	err := h.Handle(context.Background(), "not-a-uuid")

	assert.ErrorIs(t, err, errors.ErrParams)
}

func TestCancelStudioTaskHandler_Handle_ArtifactError(t *testing.T) {
	repoErr := errors.ErrNoRecord.Msg("artifact not found")
	h := NewCancelStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				return nil, repoErr
			},
		},
		&fakeFlowClient{
			cancelFn: func(context.Context, string) error {
				panic("client must not be called")
			},
		},
	)

	err := h.Handle(context.Background(), valobj.NewId().String())

	assert.ErrorIs(t, err, repoErr)
}

func TestCancelStudioTaskHandler_Handle_NoFlowTaskID(t *testing.T) {
	artifact := &artifactentity.Artifact{}
	artifact.Id = valobj.NewId()

	h := NewCancelStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				return artifact, nil
			},
		},
		&fakeFlowClient{
			cancelFn: func(context.Context, string) error {
				panic("client must not be called")
			},
		},
	)

	err := h.Handle(context.Background(), artifact.Id.String())

	assert.ErrorIs(t, err, errors.ErrNoRecord)
}

func TestCancelStudioTaskHandler_Handle_ClientError(t *testing.T) {
	artifact := &artifactentity.Artifact{FlowTaskId: "flow-id"}
	artifact.Id = valobj.NewId()
	clientErr := errors.ErrNoRecord.Msg("studio task not found")

	h := NewCancelStudioTaskHandler(
		&fakeArtifactRepo{
			findByIdFn: func(context.Context, valobj.Id) (*artifactentity.Artifact, error) {
				return artifact, nil
			},
		},
		&fakeFlowClient{
			cancelFn: func(context.Context, string) error {
				return clientErr
			},
		},
	)

	err := h.Handle(context.Background(), artifact.Id.String())

	assert.ErrorIs(t, err, clientErr)
}
