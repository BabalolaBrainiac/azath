package scanner

import "errors"

var (
	// ErrInvalidToken indicates an invalid token format
	ErrInvalidToken = errors.New("invalid token format")

	// ErrTokenExpired indicates an expired token
	ErrTokenExpired = errors.New("token has expired")

	// ErrInvalidEncoding indicates invalid encoding
	ErrInvalidEncoding = errors.New("invalid encoding")

	// ErrValidationFailed indicates validation failed
	ErrValidationFailed = errors.New("validation failed")

	// ErrFileTooLarge indicates a file is too large to scan
	ErrFileTooLarge = errors.New("file too large")

	// ErrInvalidPattern indicates an invalid regex pattern
	ErrInvalidPattern = errors.New("invalid regex pattern")

	// ErrContextAnalysisFailed indicates context analysis failed
	ErrContextAnalysisFailed = errors.New("context analysis failed")
)
