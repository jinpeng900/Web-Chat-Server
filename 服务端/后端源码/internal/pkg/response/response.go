package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"network-chat-go/internal/pkg/apperror"
)

type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func JSON(w http.ResponseWriter, status int, code int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Body{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func OK(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusOK, 0, "ok", data)
}

func Error(w http.ResponseWriter, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		JSON(w, http.StatusOK, appErr.Code, appErr.Message, nil)
		return
	}
	JSON(w, http.StatusInternalServerError, 50000, "系统错误", nil)
}
