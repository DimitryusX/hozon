package server_test

import (
	"testing"

	"github.com/DimitryusX/hozon/hozon-web/internal/server"
)

func TestMapErrorCode(t *testing.T) {
	cases := map[string]int{
		server.CodeValidationError:       400,
		server.CodeInvalidCredentials:    401,
		server.CodeUnauthorized:          401,
		server.CodeNameAlreadyExists:     409,
		server.CodeSnapshotAlreadyExists: 409,
		server.CodeSnapshotNotFound:      404,
		server.CodeChecksumMismatch:      400,
		server.CodeUploadTooLarge:        413,
		server.CodeInternalError:         500,
		"unknown":                        500,
	}
	for code, want := range cases {
		if got := server.MapErrorCode(code); got != want {
			t.Fatalf("%s: got %d want %d", code, got, want)
		}
	}
}
