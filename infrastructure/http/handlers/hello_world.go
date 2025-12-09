package handlers

import (
	"encoding/json"
	au "git.mytaxi.lk/type-b-assessment/app/usecases"
	m "git.mytaxi.lk/type-b-assessment/domain/http"
	"net/http"
	"strings"
)

type helloWorld struct{}

func NewHelloWorld() http.Handler {
	return &helloWorld{}
}

func (h *helloWorld) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	req, err := h.DecodeRequest(r)
	if err != nil {
		HandleError(w, err)
		return
	}

	usecase := au.NewHelloWorldUseCase()
	res, err := usecase.Do(req)
	if err != nil {
		HandleError(w, err)
		return
	}

	err = h.EncodeResponse(w, res)
	if err != nil {
		HandleError(w, err)
		return
	}
}

func (h *helloWorld) DecodeRequest(r *http.Request) (req m.HelloWorldRequest, err error) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	req.Name = name
	return req, nil
}

func (h *helloWorld) EncodeResponse(w http.ResponseWriter, res interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(res)
}
