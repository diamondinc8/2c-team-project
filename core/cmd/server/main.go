package main

import (
	"2c-team-project/core/config"
	"2c-team-project/core/router"
	"2c-team-project/core/store"
	"log"
	"net/http"
)

// func healthHandler(db *sql.DB) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		user, err := store.GetUserByID(db, 1)
// 		if err != nil {
// 			http.Error(w, "Database error", http.StatusInternalServerError)
// 			return
// 		}

// 		w.Header().Set("Content-Type", "application/json")
// 		w.WriteHeader(http.StatusOK)
// 		json.NewEncoder(w).Encode(user)
// 	}
// }

func main() {
	conf, err := config.New()
	if err != nil {
		log.Fatal(err)
		return
	}

	database, err2 := store.NewPostgresDb(conf)
	if err2 != nil {
		log.Fatal(err2)
		return
	}

	// http.HandleFunc("/health", healthHandler(database))
	mux := router.NewRouter(database)

	log.Println("Core started on :8080")

	err3 := http.ListenAndServe(":8080", mux)
	if err3 != nil {
		log.Fatal(err)
	}

	defer database.Close()
}
