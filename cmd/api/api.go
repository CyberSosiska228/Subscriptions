package main

import (
	"log"
	"net/http"
	repo "online-subscriptions/internal/adapters/postgresql/sqlc"
	"online-subscriptions/internal/config"
	subscriptions "online-subscriptions/internal/subscriptions_service"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

type application struct {
	conf *config.Config
	db   *pgx.Conn
}

type dbConfig struct {
	dbStr string
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(time.Duration(app.conf.Server.TimeoutSec) * time.Second))

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: strings.Split(app.conf.CORS.AllowedOrigins, ","),
		AllowedMethods: strings.Split(app.conf.CORS.AllowedMethods, ","),
		AllowedHeaders: strings.Split(app.conf.CORS.AllowedHeaders, ","),
	}))

	r.Use(middleware.Logger)

	r.Route(app.conf.App.ApiPrefix, func(r chi.Router) {
		if app.conf.Server.Environment != "production" {
			r.Get("/swagger/*", httpSwagger.Handler(
				httpSwagger.URL("swagger/doc.json"),
			))
		}

		r.Get("/health", func(w http.ResponseWriter, h *http.Request) { w.Write([]byte("Alive for now")) })

		r.Route("/subscriptions", func(r chi.Router) {
			subService := subscriptions.NewService(repo.New(app.db), app.db)
			subHandler := subscriptions.NewHandler(subService)
			r.Post("/create", subHandler.CreateEntry)
			r.Get("/{id}", subHandler.GetEntryById)
			r.Put("/{id}", subHandler.ReplaceEntry)
			r.Delete("/{id}", subHandler.DeleteEntryByID)
			r.Get("/", subHandler.ListEntries)
			r.Get("/aggregate", subHandler.AggreageteSum)
		})
	})
	return r
}

func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:    ":" + strconv.Itoa(app.conf.Server.Port),
		Handler: h,
	}

	log.Printf("Server started at addr: %s", srv.Addr)

	return srv.ListenAndServe()
}
