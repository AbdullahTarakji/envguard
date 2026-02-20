package sync

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	plaintext := []byte("DATABASE_URL=postgres://localhost/db\nPORT=3000\n")
	password := "test-password-123"

	encrypted, err := Encrypt(plaintext, password)
	if err != nil {
		t.Fatalf("encrypt error: %v", err)
	}

	decrypted, err := Decrypt(encrypted, password)
	if err != nil {
		t.Fatalf("decrypt error: %v", err)
	}

	if string(decrypted) != string(plaintext) {
		t.Errorf("round trip failed: got %q, want %q", decrypted, plaintext)
	}
}

func TestDecryptWrongPassword(t *testing.T) {
	plaintext := []byte("SECRET=value")
	encrypted, err := Encrypt(plaintext, "correct")
	if err != nil {
		t.Fatal(err)
	}

	_, err = Decrypt(encrypted, "wrong")
	if err == nil {
		t.Error("expected error with wrong password")
	}
}

func TestEncryptDecryptFile(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, ".env")
	encPath := filepath.Join(dir, ".env.enc")
	outPath := filepath.Join(dir, ".env.decrypted")

	content := "KEY=value\nSECRET=s3cret\n"
	_ = os.WriteFile(inPath, []byte(content), 0644)

	err := EncryptFile(inPath, encPath, "mypass")
	if err != nil {
		t.Fatalf("encrypt file: %v", err)
	}

	err = DecryptFile(encPath, outPath, "mypass")
	if err != nil {
		t.Fatalf("decrypt file: %v", err)
	}

	result, _ := os.ReadFile(outPath)
	if string(result) != content {
		t.Errorf("file round trip failed: got %q", result)
	}
}

func TestEncryptProducesDifferentOutput(t *testing.T) {
	plaintext := []byte("KEY=value")
	password := "pass"

	enc1, _ := Encrypt(plaintext, password)
	enc2, _ := Encrypt(plaintext, password)

	if string(enc1) == string(enc2) {
		t.Error("encryptions should produce different output due to random salt/nonce")
	}
}
