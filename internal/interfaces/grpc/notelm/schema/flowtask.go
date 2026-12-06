package schema

import (
	"time"

	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"

	studiotaskv1 "github.com/gonotelm-lab/apis-go-client/apps/notelm/dev/studiotask/v1"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func ToProtoFlowTask(info *flow.TaskInfo) *studiotaskv1.FlowTask {
	if info == nil {
		return nil
	}

	return &studiotaskv1.FlowTask{
		Id:                info.ID,
		Namespace:         info.Namespace,
		TaskType:          info.TaskType,
		Payload:           info.Payload,
		Result:            info.Result,
		Error:             info.Error,
		State:             ToProtoFlowTaskState(info.State),
		CreateTime:        timeToProto(info.CreateTime),
		UpdateTime:        timeToProto(info.UpdateTime),
		NextRunTime:       timeToProto(info.NextRunTime),
		LastHeartbeatTime: timeToProto(info.LastHeartbeatTime),
		MaxRetry:          int64(info.MaxRetry),
		AttemptNo:         int32(info.AttemptNo),
		WorkerId:          info.WorkerID,
	}
}

func ToProtoFlowTaskState(state flow.TaskState) studiotaskv1.FlowTask_State {
	switch state {
	case flow.TaskStateInited:
		return studiotaskv1.FlowTask_STATE_INITED
	case flow.TaskStateRunning:
		return studiotaskv1.FlowTask_STATE_RUNNING
	case flow.TaskStateDone:
		return studiotaskv1.FlowTask_STATE_DONE
	case flow.TaskStateFailed:
		return studiotaskv1.FlowTask_STATE_FAILED
	case flow.TaskStateCancelled:
		return studiotaskv1.FlowTask_STATE_CANCELLED
	default:
		return studiotaskv1.FlowTask_STATE_UNSPECIFIED
	}
}

func timeToProto(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}
