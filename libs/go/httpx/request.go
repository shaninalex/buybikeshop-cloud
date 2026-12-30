package httpx

import (
	"buybikeshop/libs/go/errs"
	"encoding/json"
	"net/http"
	"strconv"
)

type Validatable interface {
	Verify() error
}

func BindPayload[T Validatable](req *http.Request, payload T) (*T, error) {
	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return nil, err
	}
	if err := payload.Verify(); err != nil {
		return nil, err
	}

	return &payload, nil
}

// QueryInt reads an optional integer query parameter.
func QueryInt(r *http.Request, key string, fallback int) (int, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, errs.Validation("INVALID_QUERY_PARAM", key+" must be an integer")
	}
	return n, nil
}

// QueryInt64 reads an optional int64 query parameter.
func QueryInt64(r *http.Request, key string) (int64, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, errs.Validation("INVALID_QUERY_PARAM", key+" must be an integer")
	}
	return n, nil
}

// PathInt64 reads an integer path value, e.g. {id} from "GET /products/{id}".
func PathInt64(r *http.Request, key string) (int64, error) {
	n, err := strconv.ParseInt(r.PathValue(key), 10, 64)
	if err != nil {
		return 0, errs.Validation("INVALID_PATH_PARAM", key+" must be an integer")
	}
	return n, nil
}
