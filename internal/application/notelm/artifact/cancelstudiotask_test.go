package artifact

import (
	"context"
	"testing"

	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func TestCancelStudioTaskHandler_Handle(t *testing.T) {
	var gotID string

	h := NewCancelStudioTaskHandler(&fakeFlowClient{
		cancelFn: func(_ context.Context, id string) error {
			gotID = id
			return nil
		},
	})

	err := h.Handle(context.Background(), "  flow-id  ")

	assert.NoError(t, err)
	assert.Equal(t, "flow-id", gotID)
}

func TestCancelStudioTaskHandler_Handle_EmptyID(t *testing.T) {
	h := NewCancelStudioTaskHandler(&fakeFlowClient{
		cancelFn: func(context.Context, string) error {
			panic("client must not be called")
		},
	})

	err := h.Handle(context.Background(), "   ")

	assert.ErrorIs(t, err, errors.ErrParams)
}

func TestCancelStudioTaskHandler_Handle_ClientError(t *testing.T) {
	clientErr := errors.ErrNoRecord.Msg("studio task not found")
	h := NewCancelStudioTaskHandler(&fakeFlowClient{
		cancelFn: func(context.Context, string) error {
			return clientErr
		},
	})

	err := h.Handle(context.Background(), "flow-id")

	assert.ErrorIs(t, err, clientErr)
}
