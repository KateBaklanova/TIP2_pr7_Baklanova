package http

import (
	"context"
	"html/template"
	"net/http"
	"strings"

	"kate/services/tasks/internal/client"
	"kate/services/tasks/internal/http/handler"
	"kate/services/tasks/internal/service"
	"kate/services/tasks/internal/store"
	"kate/shared/auth"
	"kate/shared/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

func StartServer(port string, authGrpcAddr string, logger *zap.Logger) {

	taskSvc := service.NewTaskService()
	authGrpc, err := client.NewAuthGrpcClient(authGrpcAddr, logger)
	if err != nil {
		logger.Fatal("Failed to connect to Auth gRPC", zap.Error(err))
	}
	defer authGrpc.Close()

	taskHandler := handler.NewTaskHandler(taskSvc, authGrpc, logger)

	profileStore := store.NewProfileStore()
	profileTmpl := template.Must(template.ParseFiles("templates/profile.html"))
	helloHtmlTmpl := template.Must(template.ParseFiles("templates/hello.html"))

	mux := http.NewServeMux()

	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			taskHandler.GetAllTasks(w, r)
		case http.MethodPost:
			taskHandler.CreateTask(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/v1/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			taskHandler.GetTaskByID(w, r)
		case http.MethodPatch:
			taskHandler.UpdateTask(w, r)
		case http.MethodDelete:
			taskHandler.DeleteTask(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		http.Redirect(w, r, "http://localhost:8081/v1/auth/login", http.StatusFound)
	})

	checkSession := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session_id")
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), "sessionID", cookie.Value)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
	}

	mux.HandleFunc("/profile", checkSession(func(w http.ResponseWriter, r *http.Request) {
		sessionID := r.Context().Value("sessionID").(string)

		switch r.Method {
		case http.MethodGet:
			profile, ok := profileStore.Get(sessionID)
			if !ok {
				csrfToken, _ := auth.RandomToken(16)
				profile = &store.Profile{
					Name:      "Студент",
					CSRFToken: csrfToken,
				}
				profileStore.Save(sessionID, profile)
			}
			data := struct {
				Name      string
				CSRFToken string
			}{
				Name:      profile.Name,
				CSRFToken: profile.CSRFToken,
			}
			if err := profileTmpl.Execute(w, data); err != nil {
				http.Error(w, "template error", http.StatusInternalServerError)
			}

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				http.Error(w, "bad form", http.StatusBadRequest)
				return
			}
			profile, ok := profileStore.Get(sessionID)
			if !ok {
				http.Error(w, "profile not found", http.StatusNotFound)
				return
			}
			tokenFromForm := r.FormValue("csrf_token")
			if tokenFromForm != profile.CSRFToken {
				http.Error(w, "invalid csrf token", http.StatusForbidden)
				return
			}
			name := strings.TrimSpace(r.FormValue("name"))
			if name == "" {
				http.Error(w, "name required", http.StatusBadRequest)
				return
			}
			profileStore.UpdateName(sessionID, name)
			http.Redirect(w, r, "/hello", http.StatusFound)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	mux.HandleFunc("/hello", checkSession(func(w http.ResponseWriter, r *http.Request) {
		sessionID := r.Context().Value("sessionID").(string)
		profile, ok := profileStore.Get(sessionID)
		if !ok {
			http.Error(w, "profile not found", http.StatusNotFound)
			return
		}
		data := struct{ Name string }{Name: profile.Name}
		if err := helloHtmlTmpl.Execute(w, data); err != nil {
			http.Error(w, "template error", http.StatusInternalServerError)
		}
	}))

	handlerWithMiddleware := middleware.RequestIDMiddleware(
		middleware.MetricsMiddleware(
			middleware.LoggingMiddleware(logger)(mux),
		),
	)

	logger.Info("Tasks HTTP server starting", zap.String("port", port))
	if err := http.ListenAndServe(":"+port, handlerWithMiddleware); err != nil {
		logger.Fatal("HTTP server failed", zap.Error(err))
	}
}
