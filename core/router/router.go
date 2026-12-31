package router

import (
	"2c-team-project/core/controller"
	"database/sql"
	"net/http"
)

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}

func URL(method string, url string) string {
	return method + " " + "/api/v1/" + url
}

func NewRouter(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc(URL("GET", "h"), healthHandler())
	mux.HandleFunc("GET /users/{id}", controller.GetUserByID(db))

	return mux
}
