package github

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"testing"

	"github.com/whosonfirst/go-webhookd/v4/receiver"	
)

func TestGitHubReceiver(t *testing.T) {

	secret := "s33kret"

	receiver_uri := fmt.Sprintf("github://?secret=%s", secret)

	ctx := context.Background()

	r, err := receiver.NewReceiver(ctx, receiver_uri)

	if err != nil {
		t.Fatalf("Failed to create new receiver, %v", err)
	}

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

	req, err := http.NewRequest("POST", "http://localhost:8080/github", bytes.NewReader(body))

	if err != nil {
		t.Fatalf("Failed to create new request, %v", err)
	}

	req.Header.Set("X-GitHub-Event", "debug")
	req.Header.Set("X-Hub-Signature-256", sig)

	req.Header.Add("Content-Length", strconv.Itoa(len(body)))

	body2, err2 := r.Receive(ctx, req)

	if err2 != nil {
		t.Fatalf("Failed to receive message, %v", err)
	}

	if !bytes.Equal(body2, body) {
		t.Fatalf("Unexpected output '%s'", string(body2))
	}
}

func TestGitHubReceiverInvalidSignature(t *testing.T) {

	ctx := context.Background()

	r, err := receiver.NewReceiver(ctx, "github://?secret=s33kret")

	if err != nil {
		t.Fatalf("Failed to create new receiver, %v", err)
	}

	body := []byte(`{"hello":"world"}`)

	sig, err := GenerateSignature(string(body), "wrong secret")

	if err != nil {
		t.Fatalf("Failed to generate signature, %v", err)
	}

	// The SHA-1 signature of body, for the correct secret
	sha1_sig := "sha1=18be1e6b325ace7c81e270e74f55cf7a2d1c6f48"

	tests := map[string]map[string]string{
		"wrong secret":              {"X-Hub-Signature-256": sig},
		"SHA-1 header only":         {"X-Hub-Signature": sha1_sig},
		"SHA-1 value in new header": {"X-Hub-Signature-256": sha1_sig},
	}

	for label, headers := range tests {

		req, err := http.NewRequest("POST", "http://localhost:8080/github", bytes.NewReader(body))

		if err != nil {
			t.Fatalf("Failed to create new request, %v", err)
		}

		req.Header.Set("X-GitHub-Event", "debug")

		for k, v := range headers {
			req.Header.Set(k, v)
		}

		_, err2 := r.Receive(ctx, req)

		if err2 == nil {
			t.Fatalf("Expected message to be rejected (%s)", label)
		}

		if err2.Code != http.StatusForbidden {
			t.Fatalf("Unexpected error code (%s): %d", label, err2.Code)
		}
	}
}
