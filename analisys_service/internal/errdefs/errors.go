package errdefs

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrAlreadyExists     = errors.New("already exists")
	ValidationErr        = errors.New("validation error")
	AuthenticationErr    = errors.New("authentication error")
	ErrPermissionDenied  = errors.New("permission denied")
	ErrInvalidFileType   = errors.New("invalid file type")
	ErrFileServiceClient = errors.New("file service client error")
)
