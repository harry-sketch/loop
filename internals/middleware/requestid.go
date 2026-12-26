package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type ctxKey int

const (
	requestCtxKeY ctxKey = iota
)

const (
	requestId = "X-Request-ID"
)

func RequestId(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		id := r.Header.Get(requestId)

		if id == "" {
			id = uuid.NewString()
		}

		w.Header().Add(requestId, id)

		context := context.WithValue(ctx, requestCtxKeY, id)

		next.ServeHTTP(w, r.WithContext(context))
	})
}

func RequestIdFromConext(ctx context.Context) string {
	requestId := ctx.Value(requestCtxKeY).(string)
	return requestId
}
