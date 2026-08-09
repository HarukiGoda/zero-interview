package auth

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"connectrpc.com/connect"

	authv1 "github.com/HarukiGoda/zero-interview/backend/gen/auth/v1"
	"github.com/HarukiGoda/zero-interview/backend/gen/auth/v1/authv1connect"
)

type Handler struct {
	authv1connect.UnimplementedAuthServiceHandler
	authService *Service
}

func NewHandler(authService *Service) *Handler {
	return &Handler{
		authService: authService,
	}
}

func (h *Handler) Login(
	ctx context.Context,
	req *connect.Request[authv1.LoginRequest],
) (*connect.Response[authv1.LoginResponse], error) {
	log.Printf("Login request: %v", req.Msg)

	if req.HTTPMethod() != http.MethodPost {
		return nil, connect.NewError(connect.CodeUnimplemented, fmt.Errorf("method not allowed"))
	}

	email := req.Msg.GetEmail()
	password := req.Msg.GetPassword()

	sessionDuration := 24 * time.Hour
	session, err := h.authService.Login(ctx, email, password, sessionDuration)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	cookie := http.Cookie{
		Name:     "session_token",
		Value:    session.ID.String(),
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   false, // true in production
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	}

	resHeader := http.Header{}
	resHeader.Add("Set-Cookie", cookie.String())

	res := connect.NewResponse(&authv1.LoginResponse{})
	res.Header().Set("Set-Cookie", cookie.String())

	return res, nil
}
