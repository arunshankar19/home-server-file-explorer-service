package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/arunshankar19/home-server-file-explorer-service/domain"
	"github.com/arunshankar19/home-server-file-explorer-service/internal/response"
)

const (
	limitQueryParamKey = "limit"
	pageQueryParamKey  = "page"

	defaultLimit = 10
	defaultPage  = 1
)

type fileHandler struct {
	fileUsecase domain.FileUsecase
}

// NewFileHandler returns an implementation of file handler
func NewFileHandler(fileUsecase domain.FileUsecase) domain.FileHandler {
	return &fileHandler{fileUsecase: fileUsecase}
}

func (h *fileHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	var err error
	limit := defaultLimit
	page := defaultPage

	limitParam := r.URL.Query().Get(limitQueryParamKey)
	pageParam := r.URL.Query().Get(pageQueryParamKey)

	if limitParam != "" {
		limit, err = strconv.Atoi(limitParam)
		if err != nil {
			response.Fail(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
			return
		}
	}
	if pageParam != "" {
		page, err = strconv.Atoi(pageParam)
		if err != nil {
			response.Fail(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
			return
		}
	}

	files, err := h.fileUsecase.ListItems(r.Context(), limit, page)
	if err != nil {
		if errors.Is(err, domain.ErrUnauthorizedUser) || errors.Is(err, domain.ErrInvalidUserID) {
			response.Fail(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
			return
		}
		response.Fail(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return
	}

	var listResponse domain.ListItemsResponseDTO

	listResponse.PrepareResponse(files, limit, page)

	response.Success(w, http.StatusOK, listResponse)
}
