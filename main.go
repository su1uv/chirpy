package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/su1uv/chirpy/internal/db"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries      *db.Queries
	platform       string
	tokenSecret    string
	polkaKey       string
}

var banWords = [3]string{
	"kerfuffle",
	"sharbert",
	"fornax",
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("couldn't load env file: %s", err.Error())
	}

	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	tokenSecret := os.Getenv("TOKEN_STRING")
	polkaKey := os.Getenv("POLKA_KEY")

	dbConn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("error connecting to the database: %v", err)
	}
	dbQueries := db.New(dbConn)

	mux := http.NewServeMux()
	srv := &http.Server{Addr: ":8080", Handler: mux}

	apiCfg := &apiConfig{dbQueries: dbQueries, platform: platform, tokenSecret: tokenSecret, polkaKey: polkaKey}

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(
		http.StripPrefix("/app", http.FileServer(http.Dir("."))),
	))
	mux.HandleFunc("GET /api/healthz", handlerHealthz)
	mux.HandleFunc("POST /api/users", apiCfg.handlerCreateUser)
	mux.HandleFunc("POST /api/chirps", apiCfg.handlerCreateChirp)
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerGetChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handlerGetChirp)
	mux.HandleFunc("POST /api/login", apiCfg.handlerLoginUser)
	mux.HandleFunc("POST /api/refresh", apiCfg.handlerRefresh)
	mux.HandleFunc("POST /api/revoke", apiCfg.handlerRevoke)
	mux.HandleFunc("PUT /api/users", apiCfg.handlerUpdateUser)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.handlerDeleteChirp)

	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)

	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.handlerUserUpgradedWebhook)

	log.Fatal(http.ListenAndServe(srv.Addr, srv.Handler))
}
