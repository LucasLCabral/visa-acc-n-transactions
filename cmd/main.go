package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/db"
	"github.com/LucasLCabral/visa-acc-n-transactions/internal/handlers"
	"github.com/LucasLCabral/visa-acc-n-transactions/internal/repository"
	"github.com/LucasLCabral/visa-acc-n-transactions/internal/service"
)

func main() {
	dbConn, err := db.InitDB()
	if err != nil {
		log.Fatalf("db init: %v", err)
	}
	defer dbConn.Close()
	fmt.Println("Database initialized.")

	// Dependency injection: Repository -> Service -> Handler
	accountRepo := repository.NewPostgresAccountRepository(dbConn)
	accountService := service.NewAccountService(accountRepo)
	accountHandler := handlers.NewAccountHandler(accountService)

	transactionRepo := repository.NewPostgresTransactionRepository(dbConn)
	transactionService := service.NewTransactionService(transactionRepo, accountRepo)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/swagger", handlers.ServeSwaggerUI)
	mux.HandleFunc("/swagger/openapi.yaml", handlers.ServeOpenAPI)
	mux.HandleFunc("/accounts", accountHandler.CreateAccount)
	mux.HandleFunc("/accounts/{account_id}", accountHandler.GetByAccountID)
	mux.HandleFunc("/transactions", transactionHandler.CreateTransaction)

	addr := ":8080"
	if a := os.Getenv("PORT"); a != "" {
		addr = ":" + a
	}
	s := &http.Server{Addr: addr, Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
	log.Printf("listening %s", addr)
	log.Fatal(s.ListenAndServe())
}
