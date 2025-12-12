package service

import (
	"analisysservice/internal/errdefs"
	"analisysservice/internal/model"
	"common_library/logging"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AnalisysRepository interface {
	CreateAnalisys(ctx context.Context, input *model.RepositoryCreateAnalisysInput) (*model.Analisys, error)
	GetAnalisysById(ctx context.Context, id uuid.UUID) (*model.Analisys, error)
	UpdateAnalisys(ctx context.Context, input *model.RepositoryUpdateAnalisysInput) (*model.Analisys, error)
}

type AnalisysService struct {
	repo AnalisysRepository
}

func NewAnalisysService(repo AnalisysRepository) *AnalisysService {
	return &AnalisysService{
		repo: repo,
	}
}

func (s *AnalisysService) InitAnalisys(ctx context.Context, fileId uuid.UUID, fileLink string) (*model.Analisys, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	input := &model.RepositoryCreateAnalisysInput{
		Id:     id,
		FileId: fileId,
		Status: model.AnalisysStatusPending,
	}

	analisys, err := s.repo.CreateAnalisys(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to create analisys: %w", err)
	}

	bgCtx := context.Background()
	if logger, ok := logging.GetFromContext(ctx); ok {
		bgCtx = logging.ContextWithLogger(bgCtx, logger)
	}

	go func() {
		if err := s.performAnalisys(bgCtx, analisys.Id, fileLink); err != nil {
			if logger, ok := logging.GetFromContext(bgCtx); ok {
				logger.Error(bgCtx, "failed to perform analisys", zap.Error(err), zap.String("analisys_id", analisys.Id.String()))
			}
		}
	}()

	return analisys, nil
}

func (s *AnalisysService) performAnalisys(ctx context.Context, analisysId uuid.UUID, fileLink string) error {
	parsedURL, err := url.Parse(fileLink)
	if err != nil {
		return fmt.Errorf("failed to parse file link: %w", err)
	}
	
	extension := path.Ext(parsedURL.Path)
	
	if extension != ".txt" {
		if logger, ok := logging.GetFromContext(ctx); ok {
			logger.Info(ctx, "skipping non-txt file", zap.String("analisys_id", analisysId.String()), zap.String("extension", extension))
		}
		
		updateInput := &model.RepositoryUpdateAnalisysInput{
			Id:           analisysId,
			Status:       model.AnalisysStatusCompleted,
			IsPlagiarism: nil,
		}
		_, err := s.repo.UpdateAnalisys(ctx, updateInput)
		return err
	}

	content, err := s.downloadFile(ctx, fileLink)
	if err != nil {
		updateInput := &model.RepositoryUpdateAnalisysInput{
			Id:           analisysId,
			Status:       model.AnalisysStatusFailed,
			IsPlagiarism: nil,
		}
		_, _ = s.repo.UpdateAnalisys(ctx, updateInput)
		return fmt.Errorf("failed to download file: %w", err)
	}

	isPlagiarism := len(content) > 300

	updateInput := &model.RepositoryUpdateAnalisysInput{
		Id:           analisysId,
		Status:       model.AnalisysStatusCompleted,
		IsPlagiarism: &isPlagiarism,
	}

	_, err = s.repo.UpdateAnalisys(ctx, updateInput)
	if err != nil {
		return fmt.Errorf("failed to update analisys result: %w", err)
	}

	if logger, ok := logging.GetFromContext(ctx); ok {
		logger.Info(ctx, "analisys completed", 
			zap.String("analisys_id", analisysId.String()), 
			zap.Bool("is_plagiarism", isPlagiarism),
			zap.Int("content_length", len(content)))
	}

	return nil
}

func (s *AnalisysService) GetAnalisys(ctx context.Context, id uuid.UUID) (*model.Analisys, error) {
	result, err := s.repo.GetAnalisysById(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("analisys not found: %w", errdefs.ErrNotFound)
		}
		return nil, err
	}

	return result, nil
}

func (s *AnalisysService) downloadFile(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download file: status code %d: %w", resp.StatusCode, errdefs.ErrFileServiceClient)
	}

	return io.ReadAll(resp.Body)
}
