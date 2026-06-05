package main

import (
	"database/sql"
	"log"
	"os"

	"net/http"

	"github.com/0xgeorgeassaad/Weighn/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)

	dbQueries := database.New(db)

	apiCfg := &apiConfig{
		db:          dbQueries,
		JWTSecret:   os.Getenv("JWT_SECRET"),
		polkaApiKey: os.Getenv("POLKA_KEY"),
	}

	mux := http.NewServeMux()

	filepathRoot := http.Dir(".")
	port := "8080"
	mux.Handle("/app/", http.StripPrefix("/app/", apiCfg.middlewareMetricsInc(http.FileServer(filepathRoot))))

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("GET /admin/metrics", apiCfg.metricsHandler)
	mux.HandleFunc("POST /admin/reset", apiCfg.resetHandler)

	mux.HandleFunc("POST /api/users", apiCfg.handleCreateUser)

	mux.HandleFunc("POST /api/login", apiCfg.handleUserLogin)

	mux.HandleFunc("POST /api/weighns", apiCfg.handleCreateWeighn)

	mux.HandleFunc("GET /api/weighns", apiCfg.handleGetWeighns)
	mux.HandleFunc("GET /api/weighns/{weighnID}", apiCfg.handleGetWeighn)

	mux.HandleFunc("POST /api/refresh", apiCfg.handleRefreshToken)

	mux.HandleFunc("POST /api/revoke", apiCfg.handleRevokeToken)

	mux.HandleFunc("PUT /api/users", apiCfg.handleUpdateUser)

	mux.HandleFunc("DELETE /api/weighns/{weighnID}", apiCfg.handleDeleteWeighn)

	mux.HandleFunc("POST /api/weighns/webhooks", apiCfg.handleUpdateUserWebhook)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(srv.ListenAndServe())

}
