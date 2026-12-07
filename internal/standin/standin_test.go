package standin

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func post(t *testing.T, ctx context.Context, url string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(`{"model":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	return http.DefaultClient.Do(req)
}

func TestErrorStatus(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()

	resp, err := post(t, context.Background(), srv.URL+PathStatus)
	if err != nil {
		t.Fatalf("request error = %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadGateway)
	}
	var body struct {
		Error struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Error.Code != http.StatusBadGateway {
		t.Errorf("the body is not the provider's error shape: %+v, %v", body, err)
	}
}

func TestGarbage(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()

	resp, err := post(t, context.Background(), srv.URL+PathGarbage)
	if err != nil {
		t.Fatalf("request error = %v", err)
	}
	defer resp.Body.Close()
	var body struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d, decoding: %v; want a well-formed 200", resp.StatusCode, err)
	}
	if len(body.Choices) != 1 || json.Valid([]byte(body.Choices[0].Message.Content)) {
		t.Errorf("the content should be text that is not JSON: %+v", body.Choices)
	}
}

func TestTimeoutHoldsTheRequestUntilTheCallerGivesUp(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	resp, err := post(t, ctx, srv.URL+PathTimeout)
	if err == nil {
		resp.Body.Close()
		t.Fatal("the request was answered; it should hang until the caller gives up")
	}
	if elapsed := time.Since(start); elapsed < 90*time.Millisecond || elapsed > 2*time.Second {
		t.Errorf("the request ended after %v, want about the caller's 100ms", elapsed)
	}
}

func TestOtherRequestsAreNotFound(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()

	resp, err := post(t, context.Background(), srv.URL+"/demo/llm/other")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("unknown path: status = %d, want 404", resp.StatusCode)
	}

	get, err := http.Get(srv.URL + PathStatus)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, get.Body)
	get.Body.Close()
	if get.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET: status = %d, want 405", get.StatusCode)
	}
}
