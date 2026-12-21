package auth

import (
	"net/http"
	"reflect"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	type test struct {
		name      string
		val       string
		want      string
		wantError string
	}

	tests := []test{
		{name: "authHeader not set", val: "", want: "", wantError: "no authorization header included"},
		{name: "malformed authHeader", val: "Wrong 0", want: "", wantError: "malformed authorization header"},
		{name: "no key", val: "ApiKey", want: "", wantError: "malformed authorization header"},
		{name: "normal authHeader", val: "ApiiKey 0123", want: "0123", wantError: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header := http.Header{}
			header.Set("Authorization", tt.val)
			got, err := GetAPIKey(header)
			if tt.wantError != "" && err == nil {
				t.Fatalf("expected error: %v, got: %v", tt.wantError, err)
			}
			if err != nil {
				if err.Error() != tt.wantError {
					t.Fatalf("expected error: %v, got: %v", tt.wantError, err)
				}
			}
			if !reflect.DeepEqual(tt.want, got) {
				t.Fatalf("expected: %v, got: %v", tt.want, got)
			}
		})
	}
}
