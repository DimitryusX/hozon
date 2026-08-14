package auth_test

import (
	"strings"
	"testing"

	"github.com/DimitryusX/hozon/hozon-web/internal/auth"
)

func TestPasswordHashing(t *testing.T) {
	hash, err := auth.HashPassword("secure-password")
	if err != nil {
		t.Fatal(err)
	}
	if !auth.CheckPassword(hash, "secure-password") {
		t.Fatal("password should match")
	}
	if auth.CheckPassword(hash, "wrong") {
		t.Fatal("wrong password should not match")
	}
}

func TestTokenHashing(t *testing.T) {
	plain, hash, err := auth.GenerateToken()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(plain, auth.TokenPrefix) {
		t.Fatalf("token prefix: %s", plain)
	}
	if auth.HashToken(plain) != hash {
		t.Fatal("hash mismatch")
	}
	if auth.HashToken(plain+"x") == hash {
		t.Fatal("different token should differ")
	}
}
