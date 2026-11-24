package auth

import (
	"testing"
	"time"
)

const secret = "test-secret-test-secret-test-secret!"

func TestSignParseRoundTrip(t *testing.T) {
	token, err := Sign(42, secret, time.Hour, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	id, err := Parse(token, secret)
	if err != nil || id != 42 {
		t.Fatalf("Parse = %d, %v; muốn 42, nil", id, err)
	}
}

func TestParseRejectsWrongSecret(t *testing.T) {
	token, _ := Sign(42, secret, time.Hour, time.Now())
	if _, err := Parse(token, secret+"x"); err == nil {
		t.Fatal("token ký bằng secret khác phải bị từ chối")
	}
}

func TestParseRejectsExpired(t *testing.T) {
	token, _ := Sign(42, secret, time.Hour, time.Now().Add(-2*time.Hour))
	if _, err := Parse(token, secret); err == nil {
		t.Fatal("token hết hạn phải bị từ chối")
	}
}

func TestPassword(t *testing.T) {
	hash, err := HashPassword("Admin@123456")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "Admin@123456") || CheckPassword(hash, "sai-mat-khau") {
		t.Fatal("CheckPassword sai")
	}
}
