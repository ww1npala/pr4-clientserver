package main

import (
	"deviceregistry/internal/handler"
	"deviceregistry/internal/repository"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		duration := time.Since(start)
		log.Printf("[HTTP] %s - %s %s (%v)", r.RemoteAddr, r.Method, r.URL.Path, duration)
	})
}

func main() {
	repo := repository.NewMemoryDeviceRepository()
	deviceHandler := handler.NewDeviceHandler(repo)

	r := chi.NewRouter()
	r.Use(LoggingMiddleware)

	r.Route("/api/v1/devices", func(r chi.Router) {
		r.Get("/", deviceHandler.ListDevices)
		r.Post("/", deviceHandler.CreateDevice)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", deviceHandler.GetDevice)
			r.Put("/", deviceHandler.UpdateDevice)
			r.Delete("/", deviceHandler.DeleteDevice)
		})
	})

	fmt.Println("=== Device Registry API (Chi Router) ===")
	fmt.Println("[СЕРВЕР] Ініціалізація сховища даних (sync.RWMutex: active)")
	fmt.Println("[СЕРВЕР] HTTP-сервер запущено на порту :8080...")

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Помилка запуску сервера: %v", err)
	}
}
