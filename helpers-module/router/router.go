package router

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

type readinessChecker interface {
	Ok() bool
}

type options struct {
	health *string

	readiness        *string
	readinessChecker readinessChecker

	metrics        *string
	metricsHandler http.HandlerFunc

	swaggerEndpoint map[string]string
}

type Option func(options *options) error

var healthRoute = "/health"

func WithHealth(route string) Option {
	route = strings.TrimPrefix(route, "/")

	return func(options *options) error {
		route := fmt.Sprintf("/%s", route)
		options.health = &route

		healthRoute = route

		return nil
	}
}

func WithReadiness(route string, checker readinessChecker) Option {
	route = strings.TrimPrefix(route, "/")

	return func(options *options) error {
		route := fmt.Sprintf("/%s", route)
		options.readiness = &route

		options.readinessChecker = checker
		return nil
	}
}

func WithSwaggerDocs(route, url string) Option {
	route = strings.TrimPrefix(route, "/")
	url = strings.TrimPrefix(url, "/")

	return func(options *options) error {
		if options.swaggerEndpoint == nil {
			options.swaggerEndpoint = make(map[string]string)
		}

		route := fmt.Sprintf("/%s", route)

		url := fmt.Sprintf("/%s", url)

		options.swaggerEndpoint[route] = url

		return nil
	}
}

func NewRouter(opts ...Option) (*chi.Mux, error) {
	r := chi.NewRouter()

	var options options
	for _, opt := range opts {
		if err := opt(&options); err != nil {
			return nil, err
		}
	}

	// middlewares
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	// логи
	r.Use(MiddlewareLogger)
	r.Use(middleware.Timeout(30 * time.Second))

	// Health check
	if options.health != nil {
		r.Get(*options.health, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("OK"))
		})
	}

	if options.swaggerEndpoint != nil {
		for route, url := range options.swaggerEndpoint {
			// swagger docs
			r.Get(route, httpSwagger.Handler(
				httpSwagger.URL(url),
			))
		}

	}

	if options.readiness != nil && options.readinessChecker != nil {
		// Rediness check
		r.Get(*options.readiness, func(w http.ResponseWriter, r *http.Request) {
			if !options.readinessChecker.Ok() {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.WriteHeader(http.StatusOK)
		})
	}

	return r, nil

}
