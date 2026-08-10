// Package http (transporte compartido) contiene lo que usan TODOS los módulos
// para hablar HTTP: el envelope de error estándar de la plataforma, helpers
// de respuesta JSON y middlewares transversales (logging, recover, auth).
package http

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

// ErrorDetail es un elemento del arreglo "details" del envelope de error.
type ErrorDetail struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
}

// ErrorBody es el envelope de error estándar de la plataforma
// (07-api/guidelines.md §7 / _shared.yaml#/components/schemas/Error).
type ErrorBody struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []ErrorDetail `json:"details,omitempty"`
	TraceID string        `json:"trace_id"`
}

type errorEnvelope struct {
	Error ErrorBody `json:"error"`
}

// WriteJSON escribe cualquier payload exitoso como JSON con el status dado.
func WriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

// WriteError escribe un error respetando el envelope estándar del contrato.
func WriteError(w http.ResponseWriter, status int, code, message string, details ...ErrorDetail) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorEnvelope{
		Error: ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
			TraceID: uuid.NewString(),
		},
	})
}

// NoContent escribe un 204 sin cuerpo (usado por logout, deactivate, etc.).
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}
