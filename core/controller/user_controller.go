package controller

import (
	"2c-team-project/core/store"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
)

func GetUserByID(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "Failed to convertation string in int64", http.StatusInternalServerError)
			return
		}
		user, err2 := store.GetUserByID(db, id)
		if err2 != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(user)
	}
}
