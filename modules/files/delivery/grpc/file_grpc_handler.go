package grpc

import (
	"context"
	"time"

	"github.com/arunshankar19/home-server-common-utils/logger"
	fileexplorer "github.com/arunshankar19/home-server-common-utils/proto/file_explorer/gen"
	"github.com/arunshankar19/home-server-file-explorer-service/domain"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fileGrpcHandler struct {
	fileexplorer.UnimplementedFileExplorerServer
	log         logger.Logger
	fileUsecase domain.FileUsecase
}

// NewFileGrpcHandler returns an implementation of files grpc handler
func NewFileGrpcHandler(l logger.Logger, fileUsecase domain.FileUsecase) domain.FileGrpcHandler {
	return &fileGrpcHandler{
		log:         l,
		fileUsecase: fileUsecase,
	}
}

// NotifyUpload stores the uploaded file details
func (h *fileGrpcHandler) NotifyUpload(ctx context.Context, fileUploadReq *fileexplorer.FileUploadRequest) (*fileexplorer.FileUploadedResponse, error) {
	file, err := validateNotifyRequest(fileUploadReq)
	if err != nil {
		h.log.Error("validation failed", map[string]any{"error": err})
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err = h.fileUsecase.InsertUploadedFileDetails(ctx, *file)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &fileexplorer.FileUploadedResponse{Success: true, Message: "successfully saved file info"}, nil
}

func validateNotifyRequest(fileUploadReq *fileexplorer.FileUploadRequest) (*domain.File, error) {

	fileID, err := uuid.Parse(fileUploadReq.FileId)
	if err != nil {
		return nil, &domain.ValidationErr{Field: "FileId"}
	}
	fileOwner, err := uuid.Parse(fileUploadReq.FileOwner)
	if err != nil {
		return nil, &domain.ValidationErr{Field: "FileOwner"}
	}
	if fileUploadReq.FileName == "" {
		return nil, &domain.ValidationErr{Field: "FileName"}
	}
	if fileUploadReq.FileSize <= 0 {
		return nil, &domain.ValidationErr{Field: "FileSize"}
	}
	if fileUploadReq.FileType == "" {
		return nil, &domain.ValidationErr{Field: "FileType"}
	}
	if fileUploadReq.FileExt == "" {
		return nil, &domain.ValidationErr{Field: "FileExt"}
	}
	if fileUploadReq.UploadedAt == 0 {
		return nil, &domain.ValidationErr{Field: "UploadedAt"}
	}
	uploadedTime := time.Unix(fileUploadReq.UploadedAt, 0)

	return &domain.File{
		FileID:     fileID,
		FileName:   fileUploadReq.FileName,
		FileSize:   int(fileUploadReq.FileSize),
		FileType:   fileUploadReq.FileType,
		FileExt:    fileUploadReq.FileExt,
		FileOwner:  fileOwner,
		UploadedAt: uploadedTime,
	}, nil
}
