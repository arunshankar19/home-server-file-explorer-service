package repository

import (
	"context"

	"github.com/arunshankar19/home-server-common-utils/observability"
	"github.com/arunshankar19/home-server-file-explorer-service/domain"
	"github.com/arunshankar19/home-server-file-explorer-service/internal/database"
)

type fileRepository struct {
	db     database.DB
	tracer observability.Tracer
}

// NewFileRepository returns an implementation of file repository
func NewFileRepository(db database.DB, tracer observability.Tracer) domain.FileRepository {
	return &fileRepository{db: db, tracer: tracer}
}

// InsertUploadedFileDetails inserts the file details to the table
func (r *fileRepository) InsertUploadedFileDetails(ctx context.Context, file domain.File) error {
	// Start a span for repository function
	ctx, span := r.tracer.StartSpan(ctx, "Repository-InsertUploadedFileDetails")
	defer span.End()
	// query to insert file details, uploaded and updated at values are the same at the time of insertion
	const query = `
	INSERT INTO files(file_id, file_name, file_size, file_type, file_ext, file_owner, uploaded_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
	`
	_, err := r.db.Exec(ctx, query, file.FileID, file.FileName, file.FileSize, file.FileType, file.FileExt, file.FileOwner, file.UploadedAt)
	return err
}

func (r *fileRepository) FetchFiles(
	ctx context.Context,
	params domain.FileFetchRequest,
) ([]domain.File, error) {

	ctx, span := r.tracer.StartSpan(ctx, "Repository-FetchFiles")
	defer span.End()

	files := make([]domain.File, 0, params.Limit)

	const query = `
	SELECT
		file_id,
		file_name,
		file_size,
		file_type,
		file_ext,
		file_owner,
		uploaded_at,
		updated_at
	FROM
		files
	WHERE
		deleted_at IS NULL
	AND
		file_owner = $1
	LIMIT $2
	OFFSET $3;
	`

	rows, err := r.db.Query(ctx, query, params.UserID, params.Limit, params.Offset)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var file domain.File
		err = rows.Scan(
			&file.FileID,
			&file.FileName,
			&file.FileSize,
			&file.FileType,
			&file.FileExt,
			&file.FileOwner,
			&file.UploadedAt,
			&file.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	if rows.Err() != nil {
		return nil, err
	}

	return files, nil
}
