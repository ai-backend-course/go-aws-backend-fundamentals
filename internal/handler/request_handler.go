package handler

import (
	"context"
	"fmt"

	"tiny-aws-go-demo/internal/service"
)

type RequestHandler struct {
	Service *service.RequestService
}

type Request struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Response struct {
	Message string `json:"message"`
}

func (h *RequestHandler) Handle(ctx context.Context, req Request) (Response, error) {
	if req.ID == "" || req.Name == "" {
		return Response{}, fmt.Errorf("missing required fields")
	}
	err := h.Service.HandleRequest(ctx, req.ID, req.Name)
	if err != nil {
		return Response{}, err
	}

	return Response{
		Message: "Request saved and queued for processing",
	}, nil
}
