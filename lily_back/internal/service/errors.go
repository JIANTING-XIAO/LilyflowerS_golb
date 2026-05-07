package service

import "errors"

var ErrNotFound = errors.New("resource not found")
var ErrUnauthorized = errors.New("unauthorized")
var ErrInvalidInput = errors.New("invalid input")
var ErrConflict = errors.New("resource conflict")
var ErrAIConfigMissing = errors.New("ai configuration is missing")
var ErrAIProviderFailed = errors.New("ai provider request failed")
var ErrAIResponseInvalid = errors.New("ai response is invalid")
