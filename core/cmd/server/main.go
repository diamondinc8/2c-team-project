package main

import (
	"2c-team-project/core/config"
	"2c-team-project/core/store"
	"log"
	"net/http"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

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

	http.HandleFunc("/health", healthHandler)

	log.Println("Core started on :8080")

	err3 := http.ListenAndServe(":8080", nil)
	if err3 != nil {
		log.Fatal(err3)
	}

	defer database.Close()
}
