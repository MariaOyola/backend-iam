package http

import "net/http"

// CORS permite que el frontend (que corre en otro origen/puerto — típico en
// desarrollo: localhost:8081 hablándole a localhost:8080) pueda llamar a
// esta API desde el navegador. Sin esto, el navegador bloquea la petición
// ANTES de que le llegue a Go — por eso el error se ve como "no conecta".
//
// En desarrollo se permite cualquier origen (*). En producción, esto
// debería restringirse a los dominios reales del frontend.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// El navegador manda un OPTIONS "de prueba" (preflight) antes del
		// POST/DELETE real. Hay que responderlo con 204 y cortar ahí,
		// sin pasarlo al resto de la app.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
