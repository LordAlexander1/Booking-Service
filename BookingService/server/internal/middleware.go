package internal

import (
	"errors"
	"log/slog"
	"net/http"
	"time"
)

func ErrorMiddleware(next AppHandler, logger *slog.Logger) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()
		err := next(w, req)
		var (
			writingSample *WritingErr
			dFSample      *DFError
		)
		switch {
		case err == nil:
			logger.Info(
				"query finished successfully",
				"method", req.Method,
				"path", req.URL.Path,
				"duration", time.Since(start),
			)
		case errors.Is(err, UnknownRoomErr):
			logger.Info(
				"incorrect room",
				"method", req.Method,
				"path", req.URL.Path,
				"duration", time.Since(start),
			)
		case errors.Is(err, IncorrectInput):
			logger.Info(
				"incorrect input for query",
				"method", req.Method,
				"path", req.URL.Path,
				"duration", time.Since(start),
			)
		case errors.As(err, &writingSample):
			logger.Error(
				"while writing answer",
				"method", req.Method,
				"path", req.URL.Path,
				"error", err,
				"duration", time.Since(start),
			)
		case errors.As(err, &dFSample):
			logger.Error(
				"from database",
				"method", req.Method,
				"path", req.URL.Path,
				"error", err,
				"duration", time.Since(start),
			)
		default:
			logger.Error(
				"unknown error",
				"method", req.Method,
				"path", req.URL.Path,
				"error", err,
				"duration", time.Since(start),
			)
		}
	})
}
