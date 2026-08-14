package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode json response", "err", err)
	}
}

const (
	CodeValidationError       = "validation_error"
	CodeInvalidCredentials    = "invalid_credentials"
	CodeUnauthorized          = "unauthorized"
	CodeNameAlreadyExists     = "name_already_exists"
	CodeSnapshotAlreadyExists = "snapshot_already_exists"
	CodeSnapshotNotFound      = "snapshot_not_found"
	CodeChecksumMismatch      = "checksum_mismatch"
	CodeUploadTooLarge        = "upload_too_large"
	CodeInternalError         = "internal_error"
)

func MapErrorCode(code string) int {
	switch code {
	case CodeValidationError:
		return http.StatusBadRequest
	case CodeInvalidCredentials:
		return http.StatusUnauthorized
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeNameAlreadyExists:
		return http.StatusConflict
	case CodeSnapshotAlreadyExists:
		return http.StatusConflict
	case CodeSnapshotNotFound:
		return http.StatusNotFound
	case CodeChecksumMismatch:
		return http.StatusBadRequest
	case CodeUploadTooLarge:
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusInternalServerError
	}
}
