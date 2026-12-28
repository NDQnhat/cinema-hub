package security

import (
	"encoding/json"
	"net/http"
)

// securityFilterResponse matches JwtAuthEntryPoint.java:28 and JwtAccessDeniedHandler.java:28:
// {"success":false,"message":"Unauthorized|Forbidden: ...","data":null} (explicit null, no extra fields).
type securityFilterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// WriteAuthEntryPoint writes HTTP 401 matching JwtAuthEntryPoint.java verbatim.
func WriteAuthEntryPoint(w http.ResponseWriter, _ *http.Request, message string) {
	if message == "" {
		message = "Authentication required"
	}
	writeSecurityJSON(w, http.StatusUnauthorized, "Unauthorized: "+message)
}

// WriteAccessDenied writes HTTP 403 matching JwtAccessDeniedHandler.java verbatim.
func WriteAccessDenied(w http.ResponseWriter, _ *http.Request, message string) {
	if message == "" {
		message = "Access denied"
	}
	writeSecurityJSON(w, http.StatusForbidden, "Forbidden: "+message)
}

func writeSecurityJSON(w http.ResponseWriter, status int, msg string) {
	payload, _ := json.Marshal(securityFilterResponse{
		Success: false,
		Message: msg,
		Data:    nil,
	})
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}
