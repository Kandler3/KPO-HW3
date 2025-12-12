package handler

import (
	"analisysservice/internal/errdefs"
	"analisysservice/internal/model"
	pb "analisysservice/pkg/api"
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AnalisysService interface {
	InitAnalisys(ctx context.Context, fileId uuid.UUID, fileLink string) (*model.Analisys, error)
	GetAnalisys(ctx context.Context, id uuid.UUID) (*model.Analisys, error)
}

type AnalisysHandler struct {
	pb.UnimplementedAnalisysServiceServer
	analisysService AnalisysService
}

func NewAnalisysHandler(analisysService AnalisysService) *AnalisysHandler {
	return &AnalisysHandler{analisysService: analisysService}
}

func (h *AnalisysHandler) InitAnalisys(ctx context.Context, req *pb.InitAnalisysRequest) (*pb.Analisys, error) {
	fileId, err := uuid.Parse(req.FileId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if req.FileLink == "" {
		return nil, status.Error(codes.InvalidArgument, "file_link is required")
	}

	analisys, err := h.analisysService.InitAnalisys(ctx, fileId, req.FileLink)
	if err != nil {
		return nil, mapError(err)
	}

	return toPbAnalisys(analisys), nil
}

func (h *AnalisysHandler) GetAnalisys(ctx context.Context, req *pb.GetAnalisysRequest) (*pb.Analisys, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	analisys, err := h.analisysService.GetAnalisys(ctx, id)
	if err != nil {
		return nil, mapError(err, errdefs.ErrNotFound)
	}

	return toPbAnalisys(analisys), nil
}

func toPbAnalisys(analisys *model.Analisys) *pb.Analisys {
	pbAnalisys := &pb.Analisys{
		Id:        analisys.Id.String(),
		Status:    modelStatusToPbStatus(analisys.Status),
		FileId:    analisys.FileId.String(),
		CreatedAt: analisys.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: analisys.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if analisys.IsPlagiarism != nil {
		isPlagiarism := *analisys.IsPlagiarism
		pbAnalisys.IsPlagiarism = &isPlagiarism
	}

	return pbAnalisys
}

func modelStatusToPbStatus(status model.AnalisysStatus) pb.AnalisysStatus {
	switch status {
	case model.AnalisysStatusPending:
		return pb.AnalisysStatus_PENDING
	case model.AnalisysStatusCompleted:
		return pb.AnalisysStatus_COMPLETED
	case model.AnalisysStatusFailed:
		return pb.AnalisysStatus_FAILED
	default:
		return pb.AnalisysStatus_PENDING
	}
}

func mapError(err error, possibleErrors ...error) error {
	switch {
	case err == nil:
		return nil

	case errors.Is(err, errdefs.ErrAlreadyExists) && slices.Contains(possibleErrors, errdefs.ErrAlreadyExists):
		return status.Errorf(codes.AlreadyExists, err.Error())

	case errors.Is(err, errdefs.ValidationErr) && slices.Contains(possibleErrors, errdefs.ValidationErr):
		return status.Errorf(codes.InvalidArgument, err.Error())

	case errors.Is(err, errdefs.AuthenticationErr) && slices.Contains(possibleErrors, errdefs.AuthenticationErr):
		return status.Errorf(codes.Unauthenticated, err.Error())

	case errors.Is(err, errdefs.ErrNotFound) && slices.Contains(possibleErrors, errdefs.ErrNotFound):
		return status.Errorf(codes.NotFound, err.Error())

	case errors.Is(err, errdefs.ErrPermissionDenied) && slices.Contains(possibleErrors, errdefs.ErrPermissionDenied):
		return status.Errorf(codes.PermissionDenied, err.Error())

	default:
		return status.Errorf(codes.Internal, err.Error())
	}
}
