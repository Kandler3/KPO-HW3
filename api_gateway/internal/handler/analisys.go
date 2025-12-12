package handler

import (
	analisyspb "analisysservice/pkg/api"
	"common_library/logging"
	"context"
	filepb "fileservice/pkg/api"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type AnalisysHandler struct {
	analisysClient analisyspb.AnalisysServiceClient
	fileClient     filepb.FileServiceClient
}

func NewAnalisysHandler(analisysClient analisyspb.AnalisysServiceClient, fileClient filepb.FileServiceClient) *AnalisysHandler {
	return &AnalisysHandler{
		analisysClient: analisysClient,
		fileClient:     fileClient,
	}
}

func (h *AnalisysHandler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.InitAnalisys)
	r.Get("/{id}", h.GetAnalisys)
}

func (h *AnalisysHandler) InitAnalisys(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	type InitAnalisysRequest struct {
		FileId string `json:"file_id"`
	}

	var req InitAnalisysRequest
	if err := parseJSONBody(r, &req); err != nil {
		if logger, ok := logging.GetFromContext(ctx); ok {
			logger.Error(ctx, "Failed to parse request body", zap.Error(err))
		}
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.FileId == "" {
		http.Error(w, "file_id is required", http.StatusBadRequest)
		return
	}

	downloadURLResp, err := h.fileClient.GenerateDownloadURL(ctx, &filepb.GenerateDownloadURLRequest{
		FileId: req.FileId,
	})
	if err != nil {
		if logger, ok := logging.GetFromContext(ctx); ok {
			logger.Error(ctx, "Failed to get download URL from file service", zap.Error(err))
		}
		w.WriteHeader(mapErr(err))
		return
	}

	internalURL := convertPublicToInternalURL(downloadURLResp.Url)

	analisysResp, err := h.analisysClient.InitAnalisys(ctx, &analisyspb.InitAnalisysRequest{
		FileId:   req.FileId,
		FileLink: internalURL,
	})
	if err != nil {
		if logger, ok := logging.GetFromContext(ctx); ok {
			logger.Error(ctx, "Failed to init analisys", zap.Error(err))
		}
		w.WriteHeader(mapErr(err))
		return
	}

	writeJSONResponse(w, analisysResp)
}

func (h *AnalisysHandler) GetAnalisys(w http.ResponseWriter, r *http.Request) {
	handler, err := Handle[analisyspb.GetAnalisysRequest, analisyspb.Analisys](
		h.analisysClient.GetAnalisys,
		parseGetAnalisysPath,
		false,
	)
	if err != nil {
		panic(err)
	}

	handler(w, r)
}

func parseGetAnalisysPath(ctx context.Context, httpReq *http.Request, grpcReq *analisyspb.GetAnalisysRequest) error {
	id := chi.URLParam(httpReq, "id")
	if id == "" {
		return fmt.Errorf("%w: id is required", BadRequestError)
	}
	grpcReq.Id = id

	if logger, ok := logging.GetFromContext(ctx); ok {
		logger.Debug(ctx, "analisys id added to request", zap.Any("req", grpcReq))
	}
	return nil
}

func convertPublicToInternalURL(publicURL string) string {
	internalURL := strings.Replace(publicURL, "http://localhost:80/files/download", "http://minio:9000", 1)
	internalURL = strings.Replace(internalURL, "http://localhost:8080/files/download", "http://minio:9000", 1)
	return internalURL
}

