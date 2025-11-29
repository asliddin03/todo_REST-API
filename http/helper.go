package http

import (
	"errors"
	"net/http"
	"restapi/todo"
	"time"
)

func writeError(w http.ResponseWriter, err error, status int) {
	errDTO := ErrorDTO{
		Message: err.Error(),
		Time:    time.Now(),
	}
	http.Error(w, errDTO.ToString(), status)
}

func WriteErrorAuto(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, todo.ErrTaskNotFound):
		writeError(w, err, http.StatusNotFound)

	case errors.Is(err, todo.ErrTaskAlreadyExists):
		writeError(w, err, http.StatusConflict)

	default:
		writeError(w, err, http.StatusInternalServerError)
	}
}
