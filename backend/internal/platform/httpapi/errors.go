package httpapi

import (
	"encoding/json"
	"net/http"
)

const (
	CodeValidationFailed        = "VALIDATION_FAILED"
	CodeUnauthorized            = "UNAUTHORIZED"
	CodeForbidden               = "FORBIDDEN"
	CodeNotFound                = "NOT_FOUND"
	CodeConflict                = "CONFLICT"
	CodeDuplicateFeatureRequest = "DUPLICATE_FEATURE_REQUEST"
	CodeRateLimited             = "RATE_LIMITED"
	CodeInternal                = "INTERNAL"
	CodeHealthcheckFailed       = "HEALTHCHECK_FAILED"
)

type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

func WriteError(w http.ResponseWriter, status int, body ErrorBody) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorEnvelope{Error: body})
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteMessage(w http.ResponseWriter, status int, code, message string) {
	WriteError(w, status, ErrorBody{Code: code, Message: message})
}

func WriteValidation(w http.ResponseWriter, fields map[string]string) {
	WriteError(w, http.StatusBadRequest, ErrorBody{
		Code:    CodeValidationFailed,
		Message: "Validation failed",
		Fields:  fields,
	})
}
