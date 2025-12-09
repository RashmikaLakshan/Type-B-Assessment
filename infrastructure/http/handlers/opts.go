package handlers

import (
	"encoding/json"
	"git.mytaxi.lk/type-b-assessment/domain/errors"
	"log"
	"net/http"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func HandleError(w http.ResponseWriter, aErr error) {
	httpStatus := http.StatusInternalServerError

	r, ok := aErr.(errors.GeneralError)
	if !ok {
		w.WriteHeader(httpStatus)
		err := json.NewEncoder(w).Encode(nil)
		if err != nil {
			log.Println("failed to write error response:", err)
		}
	}

	res := transformErrorResponse(r)

	switch r.Type {
	case errors.ValidationError:
		httpStatus = http.StatusBadRequest
	case errors.DomainError:
		httpStatus = http.StatusBadRequest
	default:
		httpStatus = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	err := json.NewEncoder(w).Encode(res)
	if err != nil {
		log.Println("failed to write error response:", err)
	}
}

func transformErrorResponse(r errors.GeneralError) ErrorResponse {
	res := ErrorResponse{Error: errors.ServerErrorMessage}
	res.Error = r.Message
	return res
}
