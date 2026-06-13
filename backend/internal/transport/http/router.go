package router

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"digital_museum/backend/internal/config"
	"digital_museum/backend/internal/repository"
	authsvc "digital_museum/backend/internal/service/auth"
	"digital_museum/backend/internal/service/media"
	showcasesvc "digital_museum/backend/internal/service/showcase"
	"digital_museum/backend/internal/transport/http/handlers"
	"digital_museum/backend/internal/transport/http/middleware"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

func NewRouter() http.Handler {
	cfg := config.Load()

	var db *sql.DB
	if cfg.DSN != "" {
		if opened, err := sql.Open("mysql", cfg.DSN); err == nil {
			db = opened
		}
	}

	persistentRepo := repository.NewMySQLShowcaseRepository(db)
	metrics := repository.NewStorageMetrics()

	var cache repository.ShowcaseCache
	if cfg.RedisAddr != "" {
		client := redis.NewClient(&redis.Options{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		})
		cache = repository.NewRedisShowcaseCache(client)
	}

	repo := repository.NewCachedShowcaseRepository(
		persistentRepo,
		cache,
		metrics,
		cfg.RedisKeyPrefix,
		time.Duration(cfg.RedisTTLSeconds)*time.Second,
	)

	uploadService := media.NewUploadService(repo, media.NewInMemoryStorageClient())
	lifecycleService := showcasesvc.NewLifecycleService(repo)
	managementService := showcasesvc.NewManagementService(repo)

	ownerHandler := &handlers.OwnerShowcaseHandler{
		UploadService:     uploadService,
		LifecycleService:  lifecycleService,
		ManagementService: managementService,
		Repo:              repo,
	}
	publicHandler := &handlers.PublicShowcaseHandler{Repo: repo}
	authRepo := repository.NewMySQLAuthRepository()
	challengeStore := repository.NewRedisAuthChallengeStore()
	lockoutStore := repository.NewRedisAuthLockoutStore()
	authService := authsvc.NewService(authRepo, authRepo, challengeStore, lockoutStore)
	authHandler := &handlers.AuthHandler{Service: authService}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /api/public/showcase", publicHandler.ListPublished)
	mux.HandleFunc("POST /api/auth/code/send", authHandler.SendCode)
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login/password", authHandler.LoginWithPassword)
	mux.HandleFunc("POST /api/auth/login/code", authHandler.LoginWithCode)
	mux.HandleFunc("GET /api/auth/session", authHandler.Session)

	mux.Handle("/api/owner/media/upload", middleware.RequireOwner(http.HandlerFunc(ownerHandler.UploadMedia), cfg.OwnerToken))
	mux.Handle("/api/owner/showcase", middleware.RequireOwner(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			ownerHandler.CreateDraft(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}), cfg.OwnerToken))
	mux.Handle("/api/owner/showcase/", middleware.RequireOwner(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case strings.HasSuffix(path, "/publish"):
			ownerHandler.Publish(w, r)
		case strings.HasSuffix(path, "/unpublish"):
			ownerHandler.Unpublish(w, r)
		case r.Method == http.MethodPatch:
			ownerHandler.Update(w, r)
		case r.Method == http.MethodDelete:
			ownerHandler.Delete(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}), cfg.OwnerToken))

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PATCH,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		w.Header().Set("Access-Control-Expose-Headers", "X-Data-Source")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
