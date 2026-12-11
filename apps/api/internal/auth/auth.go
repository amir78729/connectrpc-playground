// Package auth implements the playground's intentionally small bearer-token
// interceptor. It is a stand-in for real session or JWT verification.
package auth

import (
	"context"
	"crypto/subtle"

	"connectrpc.com/connect/v2"
)

type userIDKey struct{}

// WithUserID stores the authenticated user on the request context.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey{}, userID)
}

// UserIDFromContext returns the user stored by Interceptor.
func UserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDKey{}).(string)
	return userID, ok && userID != ""
}

// Interceptor rejects every RPC without a matching "Authorization: Bearer
// <token>" header. In production this is where signature verification, expiry,
// scopes, and key rotation would live.
func Interceptor(token, userID string) connect.ServerInterceptor {
	expected := []byte("Bearer " + token)

	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			info, ok := connect.CallInfoForServerContext(ctx)
			if !ok {
				// CallInfo is absent only outside a Connect server. Failing
				// closed keeps direct calls from bypassing auth.
				return connect.NewError(connect.CodeUnauthenticated, "missing call metadata")
			}
			got := []byte(info.RequestHeader().Get("Authorization"))
			if subtle.ConstantTimeCompare(got, expected) != 1 {
				return connect.NewError(connect.CodeUnauthenticated, "invalid bearer token")
			}
			return next(WithUserID(ctx, userID), spec, stream)
		}
	}
}
