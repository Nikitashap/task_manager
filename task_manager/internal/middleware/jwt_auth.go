package middleware

import (
	"context"
	"net/http"
	"strconv"

	"task_manager/internal/util"
)

type ctxKey string

const (
	ctxUserIDKey   ctxKey = "userID"
	ctxUsernameKey ctxKey = "username"
)

func JWTAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("auth_token")
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		claims, err := util.ParseToken(cookie.Value)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		var userID int64
		switch v := claims["sub"].(type) {
		case float64:
			userID = int64(v)
		case string:
			id, _ := strconv.ParseInt(v, 10, 64)
			userID = id
		}

		username, _ := claims["username"].(string)

		ctx := context.WithValue(r.Context(), ctxUserIDKey, userID)
		ctx = context.WithValue(ctx, ctxUsernameKey, username)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserID(r *http.Request) int64 {
	id, _ := r.Context().Value(ctxUserIDKey).(int64)
	return id
}
