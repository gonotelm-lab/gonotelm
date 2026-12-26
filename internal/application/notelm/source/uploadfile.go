package source

import (
	"context"

	notebookservice "github.com/gonotelm-lab/gonotelm/internal/domain/notebook/service"
	sourceentity "github.com/gonotelm-lab/gonotelm/internal/domain/source/entity"
	sourcerepo "github.com/gonotelm-lab/gonotelm/internal/domain/source/repository"
	"github.com/gonotelm-lab/gonotelm/internal/port"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/gonotelm-lab/gonotelm/pkg/uuid"
)

type PresignUploadFileHandler struct {
	*baseHandler
	objectStore port.ObjectStore
	keyFactory  port.StoreKeyFactory
}

func NewPresignUploadFileHandler(
	sourceRepo sourcerepo.Repository,
	notebookAccessService *notebookservice.AccessService,
	objectStore port.ObjectStore,
	keyFactory port.StoreKeyFactory,
) *PresignUploadFileHandler {
	return &PresignUploadFileHandler{
		baseHandler: newBaseHandler(sourceRepo, notebookAccessService),
		objectStore: objectStore,
		keyFactory:  keyFactory,
	}
}

type PresignUploadFileHandleCommand struct {
	SourceId uuid.UUID
	Filename string
	MimeType string
	Size     int64
	Md5      string
}

func (h *PresignUploadFileHandler) Handle(
	ctx context.Context,
	cmd *PresignUploadFileHandleCommand,
) (*port.PresignUploadResult, error) {
	return withSourceAccess(h.baseHandler, ctx, cmd.SourceId, accessManage,
		func(ctx context.Context, source *sourceentity.Source) (*port.PresignUploadResult, error) {
			return h.presignUpload(ctx, source, cmd)
		},
	)
}

func (h *PresignUploadFileHandler) presignUpload(
	ctx context.Context,
	targetSource *sourceentity.Source,
	cmd *PresignUploadFileHandleCommand,
) (*port.PresignUploadResult, error) {
	err := targetSource.UploadFile(ctx, &sourceentity.UploadFileParams{
		Filename: cmd.Filename,
		MimeType: cmd.MimeType,
		Size:     cmd.Size,
		Md5:      cmd.Md5,
	}, h.keyFactory)
	if err != nil {
		return nil, errors.WithMessagef(err, "upload file failed, source_id=%s", cmd.SourceId)
	}

	fileContent, err := targetSource.GetFileContent()
	if err != nil {
		return nil, errors.WithMessagef(err, "get file content failed, source_id=%s", cmd.SourceId)
	}

	// get presign url for uploading the target file
	presignResult, err := h.objectStore.PresignUpload(ctx, fileContent.StoreKey, &port.UploadOptions{
		ContentType:   fileContent.Format,
		ContentLength: fileContent.Size,
		Filename:      fileContent.Filename,
		Md5:           fileContent.Md5,
	})
	if err != nil {
		return nil, errors.WithMessagef(err, "presign upload object failed, source_id=%s", cmd.SourceId)
	}

	targetSource.UpdateTitle(cmd.Filename)
	targetSource.MarkUploading()
	if err := h.updateSource(ctx, targetSource); err != nil {
		return nil, errors.WithMessagef(err, "save source failed, source_id=%s", cmd.SourceId)
	}

	return presignResult, nil
}
