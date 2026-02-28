package domain

import (
	"time"

	"github.com/google/uuid"
)

// FileDto is the dto for file
type FileDto struct {
	FileID     uuid.UUID `json:"file_id"`
	FileName   string    `json:"file_name"`
	FileSize   int       `json:"file_size"`
	FileType   string    `json:"file_type"`
	FileExt    string    `json:"file_ext"`
	FileOwner  uuid.UUID `json:"file_owner"`
	UploadedAt time.Time `json:"uploaded_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ListItemsResponseDTO represents the response dto of list items
type ListItemsResponseDTO struct {
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
	Items []FileDto `json:"items"`
}

// PrepareResponse maps the domain to response dto
func (dto *ListItemsResponseDTO) PrepareResponse(files []File, limit int, page int) {
	dto.Items = make([]FileDto, 0, limit)
	dto.Limit = limit
	dto.Page = page

	for _, fileData := range files {
		var fileDto FileDto

		fileDto.FileID = fileData.FileID
		fileDto.FileName = fileData.FileName
		fileDto.FileSize = fileData.FileSize
		fileDto.FileType = fileData.FileType
		fileDto.FileExt = fileData.FileExt
		fileDto.FileOwner = fileData.FileOwner
		fileDto.UploadedAt = fileData.UpdatedAt
		fileDto.UpdatedAt = fileData.UpdatedAt

		dto.Items = append(dto.Items, fileDto)
	}

}
