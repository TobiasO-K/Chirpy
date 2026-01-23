package api

import (
	"fmt"
	"net/http"
)




func (cfg *ApiConfig) HandlerMetrics(w http.ResponseWriter, r *http.Request) {
		htmlTemplate := `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited times!</p>
  </body>
</html>`
		
		body := htmlTemplate

		w.Header().Set("Content-Type", "text/html")

		w.Write([]byte(body))
	}



// ReadinessHandler handles the health check endpoint.
func ReadinessHandler(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}



// handlerAdminReset handles the admin reset endpoint to delete all users.
func (cfg *ApiConfig) HandlerAdminReset(w http.ResponseWriter, r *http.Request) {
	fmt.Println("handlerAdminReset called")
	
	if cfg.Platform != "dev" {
		RespondWithError(w, http.StatusForbidden, "Reset endpoint is only available in dev environment")
		return
	}

	err := cfg.DB.DeleteAllUsers(r.Context())
	if err != nil {
		fmt.Println("DeleteAllUsers error:", err)
		RespondWithError(w, http.StatusInternalServerError, "Failed to reset database")
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}