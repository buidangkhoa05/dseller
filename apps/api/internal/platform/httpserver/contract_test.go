package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

const (
	contractFile = "../../../contract/openapi.yaml"
	jsonType     = "application/json"
)

// apiContract is the OpenAPI file, ready to compare answers with.
type apiContract struct {
	doc    *openapi3.T
	router routers.Router
}

func loadContract(t *testing.T) apiContract {
	t.Helper()

	doc, err := openapi3.NewLoader().LoadFromFile(contractFile)
	if err != nil {
		t.Fatalf("load the contract: %v", err)
	}

	if err := doc.Validate(t.Context()); err != nil {
		t.Fatalf("the contract is not valid OpenAPI: %v", err)
	}

	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatalf("read the paths of the contract: %v", err)
	}

	return apiContract{doc: doc, router: router}
}

// checkAnswer returns an error when the answer to the request is not in the contract.
func (c apiContract) checkAnswer(r *http.Request, answer *httptest.ResponseRecorder) error {
	body := answer.Body.Bytes()

	// The validator reads only the first JSON value and ignores what follows.
	if !json.Valid(body) {
		return fmt.Errorf("the body is not exactly one JSON value: %q", body)
	}

	route, pathParams, err := c.router.FindRoute(r)
	if err != nil {
		return fmt.Errorf("find %s %s in the contract: %w", r.Method, r.URL.Path, err)
	}

	return openapi3filter.ValidateResponse(r.Context(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request:    r,
			PathParams: pathParams,
			Route:      route,
		},
		Status: answer.Code,
		Header: answer.Header(),
		Body:   io.NopCloser(bytes.NewReader(body)),
		// Without this, a status that the contract does not have is accepted.
		Options: &openapi3filter.Options{IncludeResponseStatus: true},
	})
}

// checkErrorBody is for answers that belong to no operation, such as an unknown path.
func (c apiContract) checkErrorBody(body []byte) error {
	if c.doc.Components == nil || c.doc.Components.Schemas["ErrorResponse"] == nil {
		return errors.New("the contract has no ErrorResponse schema")
	}

	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return fmt.Errorf("read the body %q: %w", body, err)
	}

	return c.doc.Components.Schemas["ErrorResponse"].Value.VisitJSON(value)
}

func serve(db Pinger, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	New(slog.New(slog.DiscardHandler), db).ServeHTTP(rec, r)

	return rec
}

func reachable(context.Context) error { return nil }

func unreachable(context.Context) error { return errors.New("connection refused") }

func TestAnswersMatchContract(t *testing.T) {
	contract := loadContract(t)

	tests := []struct {
		name   string
		path   string
		db     pingFunc
		status int
	}{
		{name: "alive", path: "/healthz", db: unreachable, status: http.StatusOK},
		{name: "ready", path: "/readyz", db: reachable, status: http.StatusOK},
		{name: "not ready", path: "/readyz", db: unreachable, status: http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tt.path, nil)

			answer := serve(tt.db, r)

			// The contract also allows a 503 from a healthy server, so compare the status, too.
			if answer.Code != tt.status {
				t.Errorf("got status %d, want %d", answer.Code, tt.status)
			}

			if err := contract.checkAnswer(r, answer); err != nil {
				t.Errorf("the answer does not match the contract: %v", err)
			}
		})
	}
}

func TestUnknownRoutesMatchContract(t *testing.T) {
	contract := loadContract(t)

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{name: "unknown path", method: http.MethodGet, path: "/nope"},
		{name: "unknown method", method: http.MethodPost, path: "/healthz"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			answer := serve(pingFunc(reachable), httptest.NewRequest(tt.method, tt.path, nil))

			if answer.Code != http.StatusNotFound {
				t.Errorf("got status %d, want %d", answer.Code, http.StatusNotFound)
			}

			if got := answer.Header().Get("Content-Type"); got != jsonType {
				t.Errorf("got content type %q, want %q", got, jsonType)
			}

			if err := contract.checkErrorBody(answer.Body.Bytes()); err != nil {
				t.Errorf("the body does not match the contract: %v", err)
			}
		})
	}
}

// TestContractRejectsWrongAnswers proves that the tests above can fail.
func TestContractRejectsWrongAnswers(t *testing.T) {
	const (
		okBody    = `{"status":"ok"}`
		errorBody = `{"error":{"code":"unavailable","message":"no database"}}`
	)

	contract := loadContract(t)

	tests := []struct {
		name        string
		status      int
		contentType string
		body        string
	}{
		{name: "renamed field", status: 200, contentType: jsonType, body: `{"state":"ok"}`},
		{name: "extra field", status: 200, contentType: jsonType, body: `{"status":"ok","age":1}`},
		{name: "other value", status: 200, contentType: jsonType, body: `{"status":"up"}`},
		{name: "two JSON values", status: 200, contentType: jsonType, body: okBody + okBody},
		{name: "no message", status: 503, contentType: jsonType, body: `{"error":{"code":"x"}}`},
		{name: "undeclared 500", status: 500, contentType: jsonType, body: errorBody},
		{name: "undeclared 201", status: 201, contentType: jsonType, body: okBody},
		{name: "wrong content type", status: 200, contentType: "text/plain", body: okBody},
		{name: "200 body with 503", status: 503, contentType: jsonType, body: okBody},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			answer := httptest.NewRecorder()
			answer.Header().Set("Content-Type", tt.contentType)
			answer.WriteHeader(tt.status)
			answer.Body.WriteString(tt.body)

			err := contract.checkAnswer(httptest.NewRequest(http.MethodGet, "/readyz", nil), answer)
			if err == nil {
				t.Fatal("the wrong answer was accepted")
			}
		})
	}
}

func TestContractRejectsWrongErrorBodies(t *testing.T) {
	contract := loadContract(t)

	tests := map[string]string{
		"not an error":    `{"status":"ok"}`,
		"no message":      `{"error":{"code":"not_found"}}`,
		"extra field":     `{"error":{"code":"not_found","message":"x","path":"/nope"}}`,
		"two JSON values": `{"error":{"code":"not_found","message":"x"}}{}`,
	}

	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			if err := contract.checkErrorBody([]byte(body)); err == nil {
				t.Fatal("the wrong body was accepted")
			}
		})
	}
}
