// Package rpc holds cross-cutting ConnectRPC interceptors.
package rpc

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
)

// Recovery turns a handler panic into CodeInternal and logs the stack. It is
// the outermost interceptor so it also covers auth and validation failures.
func Recovery(logger *slog.Logger) connect.ServerInterceptor {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) (err error) {
			defer func() {
				if recovered := recover(); recovered != nil {
					logger.ErrorContext(ctx, "panic in rpc",
						"procedure", spec.Procedure,
						"panic", recovered,
						"stack", string(debug.Stack()),
					)
					err = connect.NewError(connect.CodeInternal, "internal error")
				}
			}()
			return next(ctx, spec, stream)
		}
	}
}

// Logging records one line per RPC after the handler returns. Expected client
// errors are logged at warn level; server-side failures are logged at error
// level with the underlying error.
func Logging(logger *slog.Logger) connect.ServerInterceptor {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			start := time.Now()
			err := next(ctx, spec, stream)
			code := connect.CodeOf(err)
			codeLabel := "ok"
			if err != nil {
				codeLabel = code.String()
			}
			attrs := []any{
				"procedure", spec.Procedure,
				"duration", time.Since(start),
				"code", codeLabel,
			}

			switch {
			case err == nil:
				logger.InfoContext(ctx, "rpc completed", attrs...)
			case connecthttp.IsNotModifiedError(err):
				logger.DebugContext(ctx, "rpc not modified", attrs...)
			case errors.Is(err, context.Canceled) || code == connect.CodeCanceled:
				logger.DebugContext(ctx, "rpc canceled", attrs...)
			case code == connect.CodeInvalidArgument, code == connect.CodeUnauthenticated,
				code == connect.CodePermissionDenied, code == connect.CodeNotFound,
				code == connect.CodeAlreadyExists, code == connect.CodeFailedPrecondition:
				logger.WarnContext(ctx, "rpc rejected", append(attrs, "err", err)...)
			default:
				logger.ErrorContext(ctx, "rpc failed", append(attrs, "err", err)...)
			}
			return err
		}
	}
}
