package domain

import (
	"context"
	"net/http"
	"time"

	fileexplorer "github.com/arunshankar19/home-server-common-utils/proto/file_explorer/gen"
	"github.com/google/uuid"
)

// File holds file related data
type File struct {
	FileID     uuid.UUID
	FileName   string
	FileSize   int
	FileType   string
	FileExt    string
	FileOwner  uuid.UUID
	UploadedAt time.Time
	UpdatedAt  time.Time
	DeletedAt  time.Time
}

type FileFetchRequest struct {
	UserID uuid.UUID
	Offset int
	Limit  int
}

type FileRepository interface {
	FetchFiles(ctx context.Context, params FileFetchRequest) ([]File, error)
	InsertUploadedFileDetails(ctx context.Context, file File) error
}

type FileUsecase interface {
	ListItems(ctx context.Context, limit int, page int) ([]File, error)
	InsertUploadedFileDetails(ctx context.Context, file File) error
}

type FileHandler interface {
	ListItems(w http.ResponseWriter, r *http.Request)
}
type FileGrpcHandler interface {
	fileexplorer.UnsafeFileExplorerServer
	NotifyUpload(context.Context, *fileexplorer.FileUploadRequest) (*fileexplorer.FileUploadedResponse, error)
}
