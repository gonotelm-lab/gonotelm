package shared

import (
	"github.com/gonotelm-lab/gonotelm/pkg/errors"

	flowworker "github.com/gonotelm-lab/flow/client/worker"
)

func ParamErrorResult(format string, args ...any) flowworker.Result {
	err := errors.ErrParams.Msgf(format, args...)
	return flowworker.ErrorResult{
		Data:      []byte(err.Error()),
		SkipRetry: true,
	}
}
