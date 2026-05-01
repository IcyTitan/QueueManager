package logger

import (
	"encoding/json"
	"os"
	"time"
)

type Log struct {
	Level   string `json:"level"`
	Time    string `json:"@timestamp"`
	Message string `json:"message"`

	Path   string `json:"path,omitempty"`
	Method string `json:"method,omitempty"`
	Status int    `json:"status,omitempty"`
	Error  string `json:"error,omitempty"`
}

func write(l Log) {
	l.Time = time.Now().UTC().Format(time.RFC3339)

	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(l)
}

func Info(msg string) {
	write(Log{
		Level:   "info",
		Message: msg,
	})
}

func Error(msg string, err error) {
	write(Log{
		Level:   "error",
		Message: msg,
		Error:   err.Error(),
	})
}

func HTTP(method, path string, status int) {
	write(Log{
		Level:   "info",
		Method:  method,
		Path:    path,
		Status:  status,
		Message: "http_request",
	})
}
