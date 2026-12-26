package flow

import (
	"context"
	"testing"
	"time"

	flowtask "github.com/gonotelm-lab/flow/client/task/v2"
	"github.com/stretchr/testify/assert"
)

type fakeClient struct {
	SubmitFn func(ctx context.Context, taskType string, payload []byte) (string, error)
	GetFn    func(ctx context.Context, id string) (*TaskInfo, error)
	CancelFn func(ctx context.Context, id string) error
}

func (f *fakeClient) Submit(ctx context.Context, t string, p []byte) (string, error) {
	return f.SubmitFn(ctx, t, p)
}
func (f *fakeClient) Get(ctx context.Context, id string) (*TaskInfo, error) { return f.GetFn(ctx, id) }
func (f *fakeClient) Cancel(ctx context.Context, id string) error           { return f.CancelFn(ctx, id) }
func (f *fakeClient) Close() error                                          { return nil }

// validates interface shape only — real client is exercised in integration test
func TestTaskClientInterface(t *testing.T) {
	var _ TaskClient = &fakeClient{}
	var _ TaskClient = (*TaskClientImpl)(nil)
	_ = context.Background()
	_ = assert.True
}

func TestTaskInfoFromTask(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000)
	tk := &flowtask.Task{
		ID:                "flow-id",
		Namespace:         "notelm",
		TaskType:          "artifact.report",
		Payload:           []byte("payload"),
		Result:            []byte("result"),
		Error:             []byte("boom"),
		State:             flowtask.StateRunning,
		CreateTime:        now,
		UpdateTime:        now.Add(time.Second),
		NextRunTime:       now.Add(2 * time.Second),
		LastHeartbeatTime: now.Add(3 * time.Second),
		MaxRetry:          3,
		AttemptNo:         1,
		WorkerID:          42,
	}

	got := taskInfoFromTask(tk)

	assert.Equal(t, "flow-id", got.ID)
	assert.Equal(t, "notelm", got.Namespace)
	assert.Equal(t, "artifact.report", got.TaskType)
	assert.Equal(t, []byte("payload"), got.Payload)
	assert.Equal(t, []byte("result"), got.Result)
	assert.Equal(t, []byte("boom"), got.Error)
	assert.Equal(t, TaskStateRunning, got.State)
	assert.Equal(t, now, got.CreateTime)
	assert.Equal(t, now.Add(time.Second), got.UpdateTime)
	assert.Equal(t, now.Add(2*time.Second), got.NextRunTime)
	assert.Equal(t, now.Add(3*time.Second), got.LastHeartbeatTime)
	assert.Equal(t, 3, got.MaxRetry)
	assert.Equal(t, 1, got.AttemptNo)
	assert.Equal(t, int64(42), got.WorkerID)
}

func TestTaskInfoFromTask_Nil(t *testing.T) {
	assert.Nil(t, taskInfoFromTask(nil))
}
