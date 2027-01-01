package httpserver

import (
	"encoding/json"
	"net/http"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/contract"
)

// WriteJSON sends value as the response body.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status is already sent, so a failed write has no one to report to.
	_ = json.NewEncoder(w).Encode(value)
}

// WriteError sends the error shape every endpoint shares. The code is stable for
// programs; the message must not contain internal details.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, contract.ErrorResponse{
		Error: contract.ErrorDetail{Code: code, Message: message},
	})
}
