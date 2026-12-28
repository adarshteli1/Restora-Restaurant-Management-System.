package main

import (
	"Restora/internal/store"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type userkey string

const userCtx userkey = "user"

func (app *application) AuthTokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			app.unAuthorizedErr(w, r, fmt.Errorf("authorization Header is Missing"))
			return
		}
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			app.unAuthorizedErr(w, r, fmt.Errorf("authorization Header is Malformed"))
			return
		}
		token := parts[1]
		jwtToken, err := app.auth.ValidateToken(token)
		if err != nil {
			app.unAuthorizedErr(w, r, fmt.Errorf("invalid Token"))
			return
		}
		claims, _ := jwtToken.Claims.(jwt.MapClaims)

		userID, err := strconv.ParseInt(fmt.Sprintf("%.f", claims["sub"]), 10, 64)
		if err != nil {
			app.unAuthorizedErr(w, r, err)
			return
		}
		ctx := r.Context()

		user, err := app.storage.Users.GetUserById(ctx, userID)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				app.notFoundErr(w, r, err)
			default:
				app.internalServerError(w, r, err)
			}
			return
		}

		ctx = context.WithValue(ctx, userCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))

	})
}

func (app *application) CheckOwnership(RequiredRole string, next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := getUserFromCtx(r)
		allowed, err := app.checkrole(r.Context(), user, RequiredRole)
		if err != nil {
			app.internalServerError(w, r, err)
			return
		}
		if !allowed {
			app.forbiddenError(w, r, fmt.Errorf("Forbidden"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (app *application) checkrole(ctx context.Context, user *store.User, RequiredRole string) (bool, error) {
	userRole, err := app.storage.Roles.GetRoleByID(ctx, user.RoleID)
	if err != nil {
		return false, err
	}

	required, err := app.storage.Roles.GetRoleByName(ctx, RequiredRole)
	if err != nil {
		return false, err
	}
	return userRole.Level >= required.Level, nil
}
func getUserFromCtx(r *http.Request) *store.User {
	user, _ := r.Context().Value(userCtx).(*store.User)
	return user
}
