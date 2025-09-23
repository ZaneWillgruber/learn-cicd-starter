package auth

import (
	"errors"
	"net/http"
	"testing"
)

func TestApiKey(t *testing.T) {
	type test struct {
		name          string
		inputHeader   http.Header
		expectedKey   string
		expectedError error
	}

	tests := []test{
		{
			name: "Valid ApiKey",
			inputHeader: http.Header{
				"Authorization": []string{"ApiKey my-secret"},
			},
			expectedKey:   "my-secret",
			expectedError: nil,
		},
		{
			name: "Malformed - No ApiKey Prefix",
			inputHeader: http.Header{
				"Authorization": []string{"Bearer my-secret"},
			},
			expectedKey:   "",
			expectedError: errors.New("malformed authorization header"),
		},
		{
			name: "Malformed - No Space/Key",
			inputHeader: http.Header{
				"Authorization": []string{"ApiKey"},
			},
			expectedKey:   "",
			expectedError: errors.New("malformed authorization header"),
		},
		{
			name:        "No Auth Header",
			inputHeader: http.Header{
				//no Auth Header
			},
			expectedKey:   "",
			expectedError: ErrNoAuthHeaderIncluded,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			apiKey, err := GetAPIKey(tc.inputHeader)

			if apiKey != tc.expectedKey {
				t.Errorf("expected key '%s', but got '%s'", tc.expectedKey, apiKey)
			}

			if tc.expectedError != nil {
				if err == nil || err.Error() != tc.expectedError.Error() {
					t.Errorf("expected error '%v', but got '%v'", tc.expectedError, err)
				}
			} else if err != nil {
				t.Errorf("expected no error but got '%v'", err)
			}
		})
	}
}
