package data

import (
	"analisysservice/internal/model"
	"context"

	"github.com/georgysavva/scany/v2/pgxscan"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalisysRepository struct {
	db *pgxpool.Pool
}

func NewAnalisysRepository(db *pgxpool.Pool) *AnalisysRepository {
	return &AnalisysRepository{db: db}
}

func (r *AnalisysRepository) CreateAnalisys(ctx context.Context, input *model.RepositoryCreateAnalisysInput) (*model.Analisys, error) {
	query := `
INSERT INTO analisys (
 id, file_id, status
)
VALUES ($1, $2, $3)
RETURNING id, file_id, status, is_plagiarism, created_at, updated_at
`
	var result model.Analisys
	err := pgxscan.Get(ctx, r.db, &result, query,
		input.Id,
		input.FileId,
		input.Status,
	)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *AnalisysRepository) GetAnalisysById(ctx context.Context, id uuid.UUID) (*model.Analisys, error) {
	query := `
SELECT id, file_id, status, is_plagiarism, created_at, updated_at
FROM analisys
WHERE id = $1
`
	var result model.Analisys
	err := pgxscan.Get(ctx, r.db, &result, query, id)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *AnalisysRepository) UpdateAnalisys(ctx context.Context, input *model.RepositoryUpdateAnalisysInput) (*model.Analisys, error) {
	query := `
UPDATE analisys
SET status = $2, is_plagiarism = $3, updated_at = now()
WHERE id = $1
RETURNING id, file_id, status, is_plagiarism, created_at, updated_at
`
	var result model.Analisys
	err := pgxscan.Get(ctx, r.db, &result, query,
		input.Id,
		input.Status,
		input.IsPlagiarism,
	)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
