package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"

	"gophkeeper/internal/server/handlers"
	"gophkeeper/internal/server/middleware"
	"gophkeeper/internal/server/storage"
	"gophkeeper/internal/shared/auth"
)


var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	
	fmt.Printf("GophKeeper Server %s (built %s, commit %s)\n", Version, BuildTime, GitCommit)


	config := getConfig()


	db, err := storage.NewPostgresStorage(config.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	
	jwtManager := auth.NewJWTManager(config.JWTSecret, config.JWTDuration)


	authHandler := handlers.NewAuthHandler(db, jwtManager)
	dataHandler := handlers.NewDataHandler(db)


	authMiddleware := middleware.NewAuthMiddleware(jwtManager)

	
	router := mux.NewRouter()


	router.Use(middleware.CORS)
	router.Use(middleware.Logging)
	router.Use(middleware.Recovery)


	router.HandleFunc("/api/v1/register", authHandler.Register).Methods("POST")
	router.HandleFunc("/api/v1/login", authHandler.Login).Methods("POST")
	router.HandleFunc("/api/v1/health", healthCheck).Methods("GET")
	router.HandleFunc("/api/v1/version", versionInfo).Methods("GET")

	
	protected := router.PathPrefix("/api/v1").Subrouter()
	protected.Use(authMiddleware.Authenticate)

	
	protected.HandleFunc("/refresh", authHandler.Refresh).Methods("POST")

	protected.HandleFunc("/data", dataHandler.CreateData).Methods("POST")
	protected.HandleFunc("/data", dataHandler.ListData).Methods("GET")
	protected.HandleFunc("/data/{id}", dataHandler.GetData).Methods("GET")
	protected.HandleFunc("/data/{id}", dataHandler.UpdateData).Methods("PUT")
	protected.HandleFunc("/data/{id}", dataHandler.DeleteData).Methods("DELETE")
	protected.HandleFunc("/sync", dataHandler.SyncData).Methods("POST")


	server := &http.Server{
		Addr:         config.ServerAddress,
		Handler:      router,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
	}

	log.Printf("Server starting on %s", config.ServerAddress)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

type Config struct {
	ServerAddress string
	DatabaseURL   string
	JWTSecret     string
	JWTDuration   time.Duration
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
}


func getConfig() *Config {
	return &Config{
		ServerAddress: getEnv("SERVER_HOST", "localhost") + ":" + getEnv("SERVER_PORT", "8080"),
		DatabaseURL:   buildDatabaseURL(),
		JWTSecret:     getEnv("JWT_SECRET", "your-super-secret-jwt-key"),
		JWTDuration:   parseDuration(getEnv("JWT_DURATION", "24h")),
		ReadTimeout:   parseDuration(getEnv("SERVER_READ_TIMEOUT", "30s")),
		WriteTimeout:  parseDuration(getEnv("SERVER_WRITE_TIMEOUT", "30s")),
	}
}


func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseDuration(s string) time.Duration {
	duration, err := time.ParseDuration(s)
	if err != nil {
		log.Printf("Invalid duration %s, using default", s)
		return 30 * time.Second
	}
	return duration
}

// buildDatabaseURL builds PostgreSQL connection string from environment variables
func buildDatabaseURL() string {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "gophkeeper")
	password := getEnv("DB_PASSWORD", "password")
	dbname := getEnv("DB_NAME", "gophkeeper")
	sslmode := getEnv("DB_SSLMODE", "disable")

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)
}


func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"ok","timestamp":"%s"}`, time.Now().Format(time.RFC3339))
}


func versionInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"version":"%s","build_time":"%s","git_commit":"%s"}`,
		Version, BuildTime, GitCommit)
}
