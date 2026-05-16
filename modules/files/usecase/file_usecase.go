package usecase

import (
	"context"

	"github.com/arunshankar19/home-server-common-utils/logger"
	"github.com/arunshankar19/home-server-common-utils/observability"
	"github.com/arunshankar19/home-server-file-explorer-service/domain"
	"github.com/arunshankar19/home-server-file-explorer-service/internal/ctxkey"
	"github.com/google/uuid"
)

type fileUsecase struct {
	log            logger.Logger
	tracer         observability.Tracer
	fileRepository domain.FileRepository
}

// NewFileUsecase returns an implementation of file usecase
func NewFileUsecase(
	log logger.Logger,
	tracer observability.Tracer,
	fileRepo domain.FileRepository,
) domain.FileUsecase {
	return &fileUsecase{log: log, tracer: tracer, fileRepository: fileRepo}
}

func (u *fileUsecase) ListItems(ctx context.Context, limit int, page int) ([]domain.File, error) {
	ctx, span := u.tracer.StartSpan(ctx, "Usecase-ListItems")
	defer span.End()

	userIDString, ok := ctx.Value(ctxkey.UserID).(string)
	if !ok {
		u.log.Error("unauthorised user - there is no user id in context", nil)
		return nil, domain.ErrUnauthorizedUser
	}

	userID, err := uuid.Parse(userIDString)
	if err != nil {
		u.log.Error("failed to initialise multipart upload", map[string]any{"error": err})
		return nil, domain.ErrInvalidUserID
	}

	params := domain.FileFetchRequest{
		UserID: userID,
		Limit:  limit,
		Offset: (page - 1) * limit,
	}

	files, err := u.fileRepository.FetchFiles(ctx, params)
	if err != nil {
		u.log.Error("failed to fetch files from db", map[string]any{"error": err})
		return nil, err
	}

	return files, err
}

// InsertUploadedFileDetails inserts data into tables
func (u *fileUsecase) InsertUploadedFileDetails(ctx context.Context, file domain.File) error {
	ctx, span := u.tracer.StartSpan(ctx, "Usecase-InsertUploadedFileDetails")
	defer span.End()

	err := u.fileRepository.InsertUploadedFileDetails(ctx, file)
	if err != nil {
		u.log.Error("failed to insert file details to db", map[string]any{"error": err})
		return err
	}
	return nil
}
