package main

import (
	"context"
	"log"
	"net/http"

	"example/api"
)

type Handler struct {
	AreaHandler
	LocatorHandler
}

func (h *Handler) NewError(_ context.Context, err error) *api.ErrorStatusCode {
	return &api.ErrorStatusCode{
		StatusCode: 500,
		Response:   api.Error{Message: err.Error()},
	}
}

func main() {
	handler := &Handler{}

	srv, err := api.NewServer(handler)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("listening on :7070")
	if err := http.ListenAndServe(":7070", srv); err != nil {
		log.Fatal(err)
	}
}
