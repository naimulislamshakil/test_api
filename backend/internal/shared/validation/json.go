// Package validation contains bounded, strict request decoding helpers.
package validation

import (
	"encoding/json"
	"errors"
	"example.invalid/api-testing-platform/backend/internal/shared/apperror"
	"io"
	"net/http"
)

func DecodeJSON(r *http.Request, dst any, limit int64) error {
	if r.Header.Get("Content-Type") != "application/json" {
		return apperror.New(apperror.UnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json")
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, limit+1))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if _, ok := err.(*http.MaxBytesError); ok {
			return apperror.New(apperror.PayloadTooLarge, "PAYLOAD_TOO_LARGE", "Request body is too large")
		}
		if errors.Is(err, io.EOF) {
			return apperror.New(apperror.InvalidRequest, "INVALID_JSON", "Request body must contain valid JSON")
		}
		return apperror.New(apperror.InvalidRequest, "INVALID_JSON", "Request body must contain valid JSON")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if _, ok := err.(*http.MaxBytesError); ok {
			return apperror.New(apperror.PayloadTooLarge, "PAYLOAD_TOO_LARGE", "Request body is too large")
		}
		return apperror.New(apperror.InvalidRequest, "TRAILING_JSON", "Request body must contain one JSON document")
	}
	return nil
}
