package api

import (
	"encoding/json"
	"net/http"
)

func DecodeRequstBody[T any](r *http.Request) (T, error) {
	var request T
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&request)
	return request, err
}
