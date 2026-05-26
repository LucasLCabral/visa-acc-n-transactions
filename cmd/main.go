package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/db"
)

func main() {
	dbConn, err := db.InitDB()
	if err != nil {
		log.Fatalf("db init: %v", err)
	}
	defer dbConn.Close()
	fmt.Println("Database initialized.")

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("ok"))
	})

	addr := ":8080"
	if a := os.Getenv("PORT"); a != "" {
		addr = ":" + a
	}
	s := &http.Server{Addr: addr, Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
	log.Printf("listening %s", addr)
	log.Fatal(s.ListenAndServe())
}
