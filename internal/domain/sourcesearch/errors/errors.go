package errors

import "github.com/gonotelm-lab/gonotelm/pkg/errors"

const (
	CodeSearchNotFound      = 108001
	CodeSearchAlreadyExists = 108002
	CodeSearchTaskMismatch  = 108003
	CodeSearchUnAcceptable  = 108004
)

var (
	ErrSearchNotFound      = errors.ErrParams.ErrCode(CodeSearchNotFound).Msg("search not found")
	ErrSearchAlreadyExists = errors.ErrParams.ErrCode(CodeSearchAlreadyExists).Msg("search result exists")
	ErrSearchTaskMismatch  = errors.ErrPermission.ErrCode(CodeSearchTaskMismatch).Msg("search task mismatch")
	ErrSearchUnAcceptable  = errors.ErrParams.ErrCode(CodeSearchUnAcceptable).Msg("search is not acceptable")
)
