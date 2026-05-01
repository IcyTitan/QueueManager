package logger

import (
	"encoding/json"
	"net/http"
	"os"
	"time"
)

type rw struct {
	http.ResponseWriter
	status int
}

func (r *rw) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res := &rw{w, 200}
		next.ServeHTTP(res, r)
		logHTTP(r.Method, r.URL.Path, res.status)
	})
}

func logHTTP(method, path string, status int) {
	writeLog(Log{
		Level:   "info",
		Message: "http_request",
		Method:  method,
		Path:    path,
		Status:  status,
	})
}

func writeLog(l Log) {
	l.Time = time.Now().UTC().Format(time.RFC3339)
	json.NewEncoder(os.Stdout).Encode(l)
}
