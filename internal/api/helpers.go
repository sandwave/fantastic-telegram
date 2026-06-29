package api

import (
	"encoding/json"
	"net/http"
)

// writeJSON is a small helper used across all handlers.
// In C# you'd use return Ok(data) or return StatusCode(code, data) in a controller.
// Here we set headers manually — Chi doesn't abstract the response writer for you.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
