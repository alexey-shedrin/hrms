package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/user/hrms/config"
	"github.com/user/hrms/database"
	"github.com/user/hrms/handlers"
)

func main() {
	// Load configuration
	err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	cfg := config.GetConfig()

	// Initialize database
	err = database.Init(config.GetDatabaseDSN())
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if err := database.RunMigrations("migrations"); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	defer database.Close()

	// Create HTTP routes
	mux := http.NewServeMux()

	// Auth routes
	mux.HandleFunc("/api/login", handlers.LoginHandler)
	mux.HandleFunc("/api/logout", handlers.LogoutHandler)

	// Employee routes
	mux.HandleFunc("/api/subordinates", handlers.GetSubordinatesHandler)
	mux.HandleFunc("/api/employee/", handlers.GetEmployeeHandler)

	// Report routes
	mux.HandleFunc("/api/report/", handlers.GetReportHandler)

	// Serve static files
	mux.Handle("/", http.FileServer(http.Dir("./public")))

	// Enable CORS
	mux.HandleFunc("/api/", corsMiddleware(mux))

	// Print server info
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	fmt.Printf("Server starting on http://%s\n", serverAddr)
	fmt.Println("Press Ctrl+C to stop the server")

	// Start server
	if err := http.ListenAndServe(serverAddr, mux); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
		os.Exit(1)
	}
}

// corsMiddleware adds CORS headers to responses
func corsMiddleware(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	}
}
