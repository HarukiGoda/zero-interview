package user

import (
	"context"
	"fmt"
	"net/http"

	"connectrpc.com/connect"

	userv1 "github.com/HarukiGoda/zero-interview/backend/gen/user/v1"
	"github.com/HarukiGoda/zero-interview/backend/gen/user/v1/userv1connect"
)

type Handler struct {
	userv1connect.UnimplementedUserServiceHandler
	userService *Service
}

func NewHandler(userService *Service) *Handler {
	return &Handler{
		userService: userService,
	}
}

func (h *Handler) Register(
	ctx context.Context,
	req *connect.Request[userv1.RegisterRequest],
) (*connect.Response[userv1.RegisterResponse], error) {
	if req.HTTPMethod() != http.MethodPost {
		return nil, connect.NewError(
			connect.CodeUnimplemented,
			fmt.Errorf("method not allowed, use POST"),
		)
	}

	email := req.Msg.GetEmail()
	password := req.Msg.GetPassword()

	if email == "" || password == "" {
		return nil, connect.NewError(
			connect.CodeInvalidArgument,
			fmt.Errorf("email and password are required"),
		)
	}

	registerReq := &RegisterRequest{
		Email:    email,
		Password: password,
	}

	_, err := h.userService.Register(ctx, registerReq)
	if err != nil {
		return nil, connect.NewError(connect.CodeAlreadyExists, err)
	}

	res := &userv1.RegisterResponse{}

	return connect.NewResponse(res), nil
}
