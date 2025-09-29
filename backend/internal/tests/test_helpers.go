package tests

import (
	"encoding/json"
	"net/http/httptest"
)

type TestingT interface {
	Fatalf(format string, args ...interface{})
}

func decodeJSONBody(t TestingT, res *httptest.ResponseRecorder, v interface{}) {
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}
}
