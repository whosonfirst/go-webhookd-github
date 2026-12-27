package github

import (
	"io"
	"os"
	"testing"
)

func TestGenerateSignature(t *testing.T) {

	secret := "s33kret"
	expected_sig := "sha256=950f6a1d4e532188cb250a0d71994faa70de7f8435a77329e53623452e490575"

	msg := "fixtures/events/push.json"
	fh, err := os.Open(msg)

	if err != nil {
		t.Fatalf("Failed to open %s, %v", msg, err)
	}

	defer fh.Close()

	body, err := io.ReadAll(fh)

	if err != nil {
		t.Fatalf("Failed to read %s, %v", msg, err)
	}

	sig, err := GenerateSignature(string(body), secret)

	if err != nil {
		t.Fatalf("Failed to generate signature, %v", err)
	}

	if sig != expected_sig {
		t.Fatalf("Unexpected signature: %s", sig)
	}

}

func TestUnmarshalEvent(t *testing.T) {

	msg := "fixtures/events/push.json"
	fh, err := os.Open(msg)

	if err != nil {
		t.Fatalf("Failed to open %s, %v", msg, err)
	}

	defer fh.Close()

	body, err := io.ReadAll(fh)

	if err != nil {
		t.Fatalf("Failed to read %s, %v", msg, err)
	}

	_, err = UnmarshalEvent("push", body)

	if err != nil {
		t.Fatalf("Unable to unmarshal push event, %v", err)
	}
}
