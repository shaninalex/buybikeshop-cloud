package httpx

import (
	"buybikeshop/libs/go/errs"
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

func JSONResponse(w http.ResponseWriter, status int, data any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

type ErrorResponseData struct {
	Error string `json:"error"`
}

func NewErrorResponseData(err error) ErrorResponseData {
	return ErrorResponseData{Error: err.Error()}
}

func ErrorResponse(w http.ResponseWriter, status int, err error) {
	JSONResponse(w, status, NewErrorResponseData(err))
}

// Fail writes err as a JSON error response. The message of a classified error
// (validation, not found, ...) is meant for the client. Anything else may contain
// internal details (SQL, hosts, ...), so it is logged and replaced with a generic text.
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	status := StatusFromError(err)
	if errs.KindOf(err) == errs.KindInternal {
		slog.ErrorContext(r.Context(), "request failed",
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		err = errors.New(http.StatusText(status))
	}
	ErrorResponse(w, status, err)
}
