package types_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	handler "go.stellar.af/stellar-ip-ranges/api"
	"go.stellar.af/stellar-ip-ranges/constants"
	"go.stellar.af/stellar-ip-ranges/types"
)

func TestTextListRoutes(t *testing.T) {
	tests := []struct {
		path string
		want types.List
	}{
		{"/ip/gotoassist", constants.GOTOASSIST_IP4},
		{"/url/gotoassist", constants.GOTOASSIST_DOMAINS},
		{"/ip/ninja", constants.NINJA_IP4},
		{"/url/ninja", constants.NINJA_DOMAINS},
		{"/badips", types.List{"68.168.29.23", "107.174.228.78", "38.107.226.234"}},
		{"/", constants.IP_DUAL},
		{"/url", constants.DOMAINS_ALL},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.Handler(response, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			if got := response.Header().Get("Content-Type"); got != "text/plain; charset=UTF-8" {
				t.Errorf("Content-Type = %q, want plain text", got)
			}
			if got, want := response.Body.String(), tt.want.Text(); got != want {
				t.Errorf("body = %q, want %q", got, want)
			}
		})
	}
}
