package auth

import (
	"net/http"
	"testing"
)

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		want    string
		wantErr bool
	}{
		{
			name:    "missing authorization header",
			headers: http.Header{},
			wantErr: true,
		},
		{
			name: "non-bearer authorization header",
			headers: http.Header{
				"Authorization": []string{"Basic abc123"},
			},
			wantErr: true,
		},
		{
			name: "empty bearer token",
			headers: http.Header{
				"Authorization": []string{"Bearer "},
			},
			wantErr: true,
		},
		{
			name: "valid bearer token",
			headers: http.Header{
				"Authorization": []string{"Bearer my-secret-token"},
			},
			want:    "my-secret-token",
			wantErr: false,
		},
		{
			name: "authorization header with lowercase bearer is rejected by CutPrefix version",
			headers: http.Header{
				"Authorization": []string{"bearer my-secret-token"},
			},
			wantErr: true,
		},
		{
			name: "authorization header with extra leading spaces is rejected",
			headers: http.Header{
				"Authorization": []string{"  Bearer my-secret-token"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetBearerToken(tt.headers)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil and token %q", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
