package auth

import (
	"context"
	"log"

	"connectrpc.com/connect"
)

// Interceptor is a Connect interceptor that checks for a valid session cookie in the request headers.
// If a valid session is found, it adds the session to the context for use in downstream handlers.
// If no valid session is found, it returns an unauthenticated error.
func Interceptor(service *Service, exceptions []string) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(
			ctx context.Context,
			req connect.AnyRequest,
		) (connect.AnyResponse, error) {
			for _, exception := range exceptions {
				if req.Spec().Procedure == exception {
					return next(ctx, req)
				}
			}

			cookieHeader := req.Header().Get("Cookie")

			log.Printf("Incoming procedure: %s\n", req.Spec().Procedure)
			log.Printf("Cookie header: %s\n", cookieHeader)

			session, err := service.ValidateSession(ctx, cookieHeader)

			if err != nil {
				log.Printf("Error validating session: %v\n", err)
				return nil, connect.NewError(connect.CodeUnauthenticated, err)
			}

			if session == nil {
				log.Printf("No valid session found for cookie: %s\n", cookieHeader)
				return nil, connect.NewError(connect.CodeUnauthenticated, err)
			}

			log.Printf("Valid session found for user: %s\n", session.UserID)

			ctx = WithUserID(ctx, session.UserID)

			return next(ctx, req)
		}
	}
}
