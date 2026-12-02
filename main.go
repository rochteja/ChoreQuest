package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"chorequest/internal/db"
	"chorequest/internal/handlers"
	"chorequest/internal/middleware"
)

//go:embed static templates
var staticFiles embed.FS

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "/data/chorequest.db"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := db.Init(dbPath); err != nil {
		log.Fatalf("db init: %v", err)
	}
	log.Printf("Database initialized at %s", dbPath)
	if err := handlers.InitPush(); err != nil {
		log.Fatalf("push init: %v", err)
	}
	db.ResetExpiredTodos()
	go handlers.RunPushWorker()

	// Background chore reset ticker (runs every minute)
	go func() {
		for range time.Tick(time.Minute) {
			db.ResetExpiredChores()
			db.ResetExpiredTodos()
		}
	}()

	log.Printf("ChoreQuest listening on :%s", port)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           middleware.RequestLogger(middleware.RequireSitePin(newAppMux())),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func newAppMux() *http.ServeMux {
	mux := http.NewServeMux()

	// Static files
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatalf("static assets: %v", err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Serve manifest and service worker at root
	mux.HandleFunc("GET /manifest.json", serveEmbedded("static/manifest.json", "application/json"))
	mux.HandleFunc("GET /sw.js", func(w http.ResponseWriter, r *http.Request) {
		data, err := staticFiles.ReadFile("static/sw.js")
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "application/javascript")
		w.Header().Set("Service-Worker-Allowed", "/")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(data)
	})

	// SPA - all non-API routes serve index.html
	mux.HandleFunc("GET /", serveIndex)

	// Unified login (admin or user PIN)
	mux.HandleFunc("POST /api/login", handlers.UnifiedLogin)

	// Site lock screen (frontend uses this for initial PIN entry)
	mux.HandleFunc("POST /api/site/login", handlers.UnifiedLogin)
	mux.HandleFunc("GET /api/site/check", handlers.SiteCheck)
	mux.HandleFunc("POST /api/site/logout", handlers.SiteLogout)

	// User auth endpoints (kept for compatibility, but /api/login is primary)
	mux.HandleFunc("POST /api/users/login", handlers.UserLogin)
	mux.HandleFunc("POST /api/users/logout", handlers.UserLogout)
	mux.HandleFunc("GET /api/users/check", handlers.UserCheck)
	mux.HandleFunc("GET /api/users/me", handlers.GetCurrentUser)
	mux.HandleFunc("GET /api/users", handlers.ListUsers)

	// Admin login (kept for compatibility)
	mux.HandleFunc("POST /api/auth/login", handlers.Login)
	mux.HandleFunc("POST /api/auth/logout", handlers.Logout)

	// Public API
	mux.HandleFunc("GET /api/settings", handlers.GetSettings)
	mux.HandleFunc("GET /api/push/public-key", handlers.PushPublicKey)
	mux.HandleFunc("POST /api/push/subscribe", handlers.SubscribePush)
	mux.HandleFunc("POST /api/push/unsubscribe", handlers.UnsubscribePush)
	mux.HandleFunc("GET /api/kids", handlers.GetKids)
	mux.HandleFunc("GET /api/chores", handlers.GetChores)
	mux.HandleFunc("GET /api/chores/status", handlers.GetChoreStatus)
	mux.HandleFunc("POST /api/chores/{id}/complete", handlers.CompleteChore)
	mux.HandleFunc("GET /api/rewards", handlers.GetRewards)
	mux.HandleFunc("POST /api/rewards/{id}/claim", handlers.ClaimReward)

	mux.HandleFunc("GET /api/shopping/lists", handlers.GetShoppingLists)
	mux.HandleFunc("GET /api/shopping/lists/{id}/items", handlers.GetShoppingItems)
	mux.HandleFunc("POST /api/shopping/lists/{id}/items", handlers.AddShoppingItem)
	mux.HandleFunc("PUT /api/shopping/items/{id}", handlers.UpdateShoppingItem)
	mux.HandleFunc("DELETE /api/shopping/items/{id}", handlers.DeleteShoppingItem)
	mux.HandleFunc("POST /api/shopping/lists/{id}/clear-checked", handlers.ClearCheckedItems)

	mux.HandleFunc("GET /api/todos", handlers.GetTodos)
	mux.HandleFunc("POST /api/todos", handlers.AddTodo)
	mux.HandleFunc("PUT /api/todos/{id}", handlers.UpdateTodo)
	mux.HandleFunc("DELETE /api/todos/{id}", handlers.DeleteTodo)
	mux.HandleFunc("POST /api/todos/clear-checked", handlers.ClearCheckedTodos)

	mux.HandleFunc("GET /api/events", handlers.GetEvents)
	mux.HandleFunc("GET /api/events/occurrences", handlers.GetEventOccurrences)
	mux.HandleFunc("POST /api/events", handlers.CreateEvent)
	mux.HandleFunc("PUT /api/events/{id}", handlers.UpdateEvent)
	mux.HandleFunc("DELETE /api/events/{id}", handlers.DeleteEvent)

	mux.HandleFunc("GET /api/notes", handlers.GetNotes)
	mux.HandleFunc("POST /api/notes", handlers.AddNote)
	mux.HandleFunc("PUT /api/notes/{id}", handlers.UpdateNote)
	mux.HandleFunc("DELETE /api/notes/{id}", handlers.DeleteNote)

	mux.HandleFunc("GET /api/wheel/profiles", handlers.GetWheelProfiles)
	mux.HandleFunc("POST /api/wheel/profiles", handlers.CreateWheelProfile)
	mux.HandleFunc("PUT /api/wheel/profiles/{id}", handlers.UpdateWheelProfile)
	mux.HandleFunc("DELETE /api/wheel/profiles/{id}", handlers.DeleteWheelProfile)

	// Admin API (requires auth)
	admin := middleware.RequireAdmin
	mux.Handle("GET /api/admin/dashboard", admin(http.HandlerFunc(handlers.GetDashboard)))
	mux.Handle("POST /api/admin/settings", admin(http.HandlerFunc(handlers.UpdateSettings)))

	mux.Handle("POST /api/admin/users", admin(http.HandlerFunc(handlers.CreateUser)))
	mux.Handle("PUT /api/admin/users/{id}", admin(http.HandlerFunc(handlers.UpdateUserAdmin)))
	mux.Handle("DELETE /api/admin/users/{id}", admin(http.HandlerFunc(handlers.DeleteUserAdmin)))

	mux.Handle("POST /api/admin/kids", admin(http.HandlerFunc(handlers.CreateKid)))
	mux.Handle("PUT /api/admin/kids/{id}", admin(http.HandlerFunc(handlers.UpdateKid)))
	mux.Handle("DELETE /api/admin/kids/{id}", admin(http.HandlerFunc(handlers.DeleteKid)))
	mux.Handle("POST /api/admin/kids/{id}/points", admin(http.HandlerFunc(handlers.AdjustPoints)))
	mux.Handle("GET /api/admin/kids/{id}/transactions", admin(http.HandlerFunc(handlers.GetTransactions)))

	mux.Handle("POST /api/admin/chores", admin(http.HandlerFunc(handlers.CreateChore)))
	mux.Handle("PUT /api/admin/chores/{id}", admin(http.HandlerFunc(handlers.UpdateChore)))
	mux.Handle("DELETE /api/admin/chores/{id}", admin(http.HandlerFunc(handlers.DeleteChore)))
	mux.Handle("POST /api/admin/chores/{id}/reset", admin(http.HandlerFunc(handlers.ResetChore)))

	mux.Handle("POST /api/admin/rewards", admin(http.HandlerFunc(handlers.CreateReward)))
	mux.Handle("PUT /api/admin/rewards/{id}", admin(http.HandlerFunc(handlers.UpdateReward)))
	mux.Handle("DELETE /api/admin/rewards/{id}", admin(http.HandlerFunc(handlers.DeleteReward)))
	mux.Handle("GET /api/admin/claims", admin(http.HandlerFunc(handlers.GetClaims)))
	mux.Handle("POST /api/admin/claims/{id}/review", admin(http.HandlerFunc(handlers.ReviewClaim)))

	mux.Handle("POST /api/admin/shopping/lists", admin(http.HandlerFunc(handlers.CreateShoppingList)))
	mux.Handle("PUT /api/admin/shopping/lists/{id}", admin(http.HandlerFunc(handlers.UpdateShoppingList)))
	mux.Handle("DELETE /api/admin/shopping/lists/{id}", admin(http.HandlerFunc(handlers.DeleteShoppingList)))
	mux.Handle("POST /api/admin/shopping/lists/{id}/categories", admin(http.HandlerFunc(handlers.CreateShoppingCategory)))
	mux.Handle("DELETE /api/admin/shopping/categories/{id}", admin(http.HandlerFunc(handlers.DeleteShoppingCategory)))

	mux.Handle("POST /api/admin/query", admin(http.HandlerFunc(handlers.RunQuery)))
	mux.Handle("GET /api/admin/backup", admin(http.HandlerFunc(handlers.BackupDatabase)))

	return mux
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	data, err := staticFiles.ReadFile("templates/index.html")
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func serveEmbedded(path, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := staticFiles.ReadFile(path)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Write(data)
	}
}
