package model

import (
	"time"

	"github.com/google/uuid"
)

type AnalisysStatus string

const (
	AnalisysStatusPending   AnalisysStatus = "PENDING"
	AnalisysStatusCompleted AnalisysStatus = "COMPLETED"
	AnalisysStatusFailed    AnalisysStatus = "FAILED"
)

type Analisys struct {
	Id           uuid.UUID       `db:"id"`
	FileId       uuid.UUID       `db:"file_id"`
	Status       AnalisysStatus  `db:"status"`
	IsPlagiarism *bool           `db:"is_plagiarism"`
	CreatedAt    time.Time       `db:"created_at"`
	UpdatedAt    time.Time       `db:"updated_at"`
}

type RepositoryCreateAnalisysInput struct {
	Id     uuid.UUID
	FileId uuid.UUID
	Status AnalisysStatus
}

type RepositoryUpdateAnalisysInput struct {
	Id           uuid.UUID
	Status       AnalisysStatus
	IsPlagiarism *bool
}
