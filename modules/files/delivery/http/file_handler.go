package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/arunshankar19/home-server-common-utils/logger"
	"github.com/arunshankar19/home-server-common-utils/observability"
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
	log         logger.Logger
	tracer      observability.Tracer
	fileUsecase domain.FileUsecase
}

// NewFileHandler returns an implementation of file handler
func NewFileHandler(
	l logger.Logger,
	tracer observability.Tracer,
	fileUsecase domain.FileUsecase,
) domain.FileHandler {
	return &fileHandler{log: l, tracer: tracer, fileUsecase: fileUsecase}
}

func (h *fileHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.StartSpan(r.Context(), "Handler-ListItems")
	defer span.End()

	var err error
	limit := defaultLimit
	page := defaultPage

	limitParam := r.URL.Query().Get(limitQueryParamKey)
	pageParam := r.URL.Query().Get(pageQueryParamKey)

	if limitParam != "" {
		limit, err = strconv.Atoi(limitParam)
		if err != nil {
			h.log.Error("failed to convert limit value to integer", map[string]any{"error": err})
			response.Fail(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
			return
		}
	}
	if pageParam != "" {
		page, err = strconv.Atoi(pageParam)
		if err != nil {
			h.log.Error("failed to convert page value to integer", map[string]any{"error": err})
			response.Fail(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
			return
		}
	}

	files, err := h.fileUsecase.ListItems(ctx, limit, page)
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
