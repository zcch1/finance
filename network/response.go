package network

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type StandardResponse[T any] struct {
	Message *string `json:"message"`
	Data    *T      `json:"data"`
	Error   *string `json:"error"`
}

var (
	ErrInternal      = errors.New("internal error")
	ErrInvalidJSON   = errors.New("invalid JSON body")
	ErrMissingFields = errors.New("missing fields")
)

func ReadBody[T any](r *http.Request) (*T, error) {
	defer r.Body.Close()

	var body T
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, ErrInternal
	}

	return &body, nil
}

func ResponseMessage(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(&StandardResponse[any]{
		Message: &msg,
		Error:   nil,
		Data:    nil,
	})
}

func ResponseError(w http.ResponseWriter, code int, err string) {
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(&StandardResponse[any]{
		Message: nil,
		Error:   &err,
		Data:    nil,
	})
}

func ResponseJSON[T any](w http.ResponseWriter, code int, data T) {
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(&StandardResponse[T]{
		Message: nil,
		Error:   nil,
		Data:    &data,
	})

	ResponseRaw(w, code, "application/json", buf.Bytes())
}

func ResponseRaw(w http.ResponseWriter, code int, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(code)
	w.Write(body)
}

func ResponseText(w http.ResponseWriter, code int, text string) {
	ResponseRaw(w, code, "text/plain", []byte(text))
}

func ResponseRawJSON(w http.ResponseWriter, code int, body []byte) {
	ResponseRaw(w, code, "application/json", body)
}
