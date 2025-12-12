package model

import (
	"github.com/google/uuid"
)

type InitUploadInput struct {
	UploadedBy string
	Filename   string
}

type RepositoryCreateFileInput struct {
	Id         uuid.UUID
	Extension  string
	UploadedBy string
	Filename   *string
}
