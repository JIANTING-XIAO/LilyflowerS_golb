package service

import "errors"

var ErrNotFound = errors.New("resource not found")
var ErrUnauthorized = errors.New("unauthorized")
var ErrInvalidInput = errors.New("invalid input")
var ErrConflict = errors.New("resource conflict")
var ErrAIUnavailable = errors.New("ai service unavailable")
