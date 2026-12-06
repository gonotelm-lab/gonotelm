package schema

import (
	"testing"
	"time"

	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/stretchr/testify/assert"

	studiotaskv1 "github.com/gonotelm-lab/apis-go-client/apps/notelm/dev/studiotask/v1"
)

func TestToProtoStudioTask(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000)
	info := &flow.TaskInfo{
		ID:                "flow-id",
		Namespace:         "notelm",
		TaskType:          "artifact.report",
		Payload:           []byte("payload"),
		Result:            []byte("result"),
		Error:             []byte("boom"),
		State:             flow.TaskStateRunning,
		CreateTime:        now,
		UpdateTime:        now.Add(time.Second),
		NextRunTime:       now.Add(2 * time.Second),
		LastHeartbeatTime: now.Add(3 * time.Second),
		MaxRetry:          3,
		AttemptNo:         1,
		WorkerID:          42,
	}

	got := ToProtoStudioTask("artifact-id", info)

	assert.Equal(t, "artifact-id", got.GetId())
	assert.Equal(t, "flow-id", got.GetFlowTaskId())
	assert.Equal(t, "notelm", got.GetNamespace())
	assert.Equal(t, "artifact.report", got.GetTaskType())
	assert.Equal(t, []byte("payload"), got.GetPayload())
	assert.Equal(t, []byte("result"), got.GetResult())
	assert.Equal(t, []byte("boom"), got.GetError())
	assert.Equal(t, studiotaskv1.StudioTask_STATE_RUNNING, got.GetState())
	assert.Equal(t, now.UnixMilli(), got.GetCreateTime().AsTime().UnixMilli())
	assert.Equal(t, now.Add(time.Second).UnixMilli(), got.GetUpdateTime().AsTime().UnixMilli())
	assert.Equal(t, now.Add(2*time.Second).UnixMilli(), got.GetNextRunTime().AsTime().UnixMilli())
	assert.Equal(t, now.Add(3*time.Second).UnixMilli(), got.GetLastHeartbeatTime().AsTime().UnixMilli())
	assert.Equal(t, int64(3), got.GetMaxRetry())
	assert.Equal(t, int32(1), got.GetAttemptNo())
	assert.Equal(t, int64(42), got.GetWorkerId())
}

func TestToProtoStudioTask_Nil(t *testing.T) {
	assert.Nil(t, ToProtoStudioTask("artifact-id", nil))
}

func TestToProtoStudioTaskState(t *testing.T) {
	cases := map[flow.TaskState]studiotaskv1.StudioTask_State{
		flow.TaskStateUnspecified: studiotaskv1.StudioTask_STATE_UNSPECIFIED,
		flow.TaskStateInited:      studiotaskv1.StudioTask_STATE_INITED,
		flow.TaskStateRunning:     studiotaskv1.StudioTask_STATE_RUNNING,
		flow.TaskStateDone:        studiotaskv1.StudioTask_STATE_DONE,
		flow.TaskStateFailed:      studiotaskv1.StudioTask_STATE_FAILED,
		flow.TaskStateCancelled:   studiotaskv1.StudioTask_STATE_CANCELLED,
	}

	for state, want := range cases {
		assert.Equal(t, want, ToProtoStudioTaskState(state), "state=%v", state)
	}
}

func TestTimeToProto_Zero(t *testing.T) {
	assert.Nil(t, timeToProto(time.Time{}))
}
