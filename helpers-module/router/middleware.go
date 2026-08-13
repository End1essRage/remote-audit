package router

import (
	"net/http"
	"time"

	"github.com/end1essrage/remote-bash-svc/helpers/logger"
	"github.com/go-chi/chi/middleware"
	"github.com/sirupsen/logrus"
)

func MiddlewareLogger(next http.Handler) http.Handler {
	l := logger.Log("router", "middleware")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Создаем обертку для ResponseWriter для получения статуса
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		// Выполняем следующий обработчик
		next.ServeHTTP(ww, r)

		if r.URL.Path == healthRoute {
			return
		}

		// Логируем информацию о запросе
		duration := time.Since(start)

		fields := make(logrus.Fields)
		fields["router"] = "middleware"
		fields["method"] = r.Method
		fields["path"] = r.URL.Path
		fields["remote_addr"] = r.RemoteAddr
		fields["status"] = ww.Status()
		fields["duration"] = duration.String()
		fields["duration_ms"] = duration.Milliseconds()
		fields["user_agent"] = r.UserAgent()
		fields["time"] = start.Format(time.RFC3339)

		l.WithFields(fields).Info()
	})
}
