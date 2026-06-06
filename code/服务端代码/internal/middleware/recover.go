package middleware

import (
	"log"
	"net/http"

	"network-chat-go/internal/pkg/response"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic: %v", err)
				response.JSON(w, http.StatusInternalServerError, 50000, "系统错误", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
