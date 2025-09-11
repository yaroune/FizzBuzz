package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

func NewCustomLogger() *logrus.Logger {
	logger := logrus.New()

	// Set default log level
	logger.SetLevel(logrus.InfoLevel)
	logger.SetOutput(os.Stdout)
	// Add a timestamp to the log entry

	logger.SetFormatter(&logrus.JSONFormatter{})
	return logger
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       *bytes.Buffer
}

func NewResponseWriter(w http.ResponseWriter) *responseWriter {
	var buf bytes.Buffer
	return &responseWriter{w, http.StatusOK, &buf}
}

func (rw responseWriter) Write(buf []byte) (int, error) {
	rw.body.Write(buf)
	return rw.ResponseWriter.Write(buf)
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

type TextMessage struct {
	Status  int64  `json:"status"`
	Message string `json:"message"`
	ID      string `json:"id"`
}

func Log(l *logrus.Logger, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		msg := "OK"
		rw := NewResponseWriter(w)
		h.ServeHTTP(rw, r)
		fields := logrus.Fields{
			"method":  r.Method,
			"path":    r.URL.Path,
			"status":  rw.statusCode,
			"bytes":   rw.body.Len(),
			"latency": time.Since(started).String(),
		}
		if rw.statusCode >= 300 {
			var textMessage TextMessage
			err := json.Unmarshal(rw.body.Bytes(), &textMessage)
			if err != nil {
				l.Error(err)
			}
			fields["id"] = textMessage.ID
			l.WithFields(fields).Error(textMessage.Message)
			return
		}
		l.WithFields(fields).Info(msg)
	})
}
