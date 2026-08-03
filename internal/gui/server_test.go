package gui

import (
	"io"
	"net/http"
	"testing"
	"time"
)

func TestGUIServerStartsAndServesDashboard(t *testing.T) {
	srv := NewServer(0)
	url, err := srv.Start()
	if err != nil {
		t.Fatalf("Failed to start GUI server: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("Failed to connect to GUI server: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	if len(body) == 0 {
		t.Error("Dashboard body is empty")
	}
}

func TestGUIStatusAPI(t *testing.T) {
	srv := NewServer(0)
	url, err := srv.Start()
	if err != nil {
		t.Fatalf("Failed to start GUI server: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	resp, err := http.Get(url + "/api/status")
	if err != nil {
		t.Fatalf("Failed to fetch /api/status: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}
