package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unit-convertor/backend/models"
)

func TestConvertHandler(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		expectedResult float64
		expectedError  string
	}{
		{
			name: "valid conversion",
			requestBody: models.ConversionRequest{
				From:  "meter",
				To:    "kilometer",
				Value: 1000,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 1,
		},
		{
			name:           "invalid JSON",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "engine error (unknown unit)",
			requestBody: models.ConversionRequest{
				From:  "unknown",
				To:    "meter",
				Value: 1,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "unknown source unit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body []byte
			var err error
			if s, ok := tt.requestBody.(string); ok {
				body = []byte(s)
			} else {
				body, err = json.Marshal(tt.requestBody)
				if err != nil {
					t.Fatalf("Failed to marshal request body: %v", err)
				}
			}

			req, err := http.NewRequest("POST", "/convert", bytes.NewBuffer(body))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(ConvertHandler)

			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("expected status %v, got %v", tt.expectedStatus, rr.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var resp models.ConversionResponse
				err := json.NewDecoder(rr.Body).Decode(&resp)
				if err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}
				if resp.Result != tt.expectedResult {
					t.Errorf("expected result %v, got %v", tt.expectedResult, resp.Result)
				}
			} else if tt.expectedError != "" {
				if !strings.Contains(rr.Body.String(), tt.expectedError) {
					t.Errorf("expected error %v, got %v", tt.expectedError, rr.Body.String())
				}
			}
		})
	}
}
