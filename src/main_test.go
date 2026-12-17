package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRedirectHandler(t *testing.T) {
	handler := redirectHandler("https://pixelbonus.com")

	request := httptest.NewRequest(
		http.MethodGet,
		"http://pixelbonus.com/redeem?code=123",
		nil,
	)

	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMovedPermanently {
		t.Errorf("expected status %d, got %d", http.StatusMovedPermanently, response.Code)
	}

	expected := "https://pixelbonus.com/redeem?code=123"

	if got := response.Header().Get("Location"); got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}
