// Package middleware provides HTTP middleware for the web application.
package middleware

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func Logging(out io.Writer) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			fmt.Fprintf(out, "%s %s %s\n", r.Method, r.RequestURI, time.Since(start))
		})
	}
}
