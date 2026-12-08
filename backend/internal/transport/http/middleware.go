package http

import (
	"context"
	"net/http"
	"strings"

	"github.com/factory-payroll/backend/internal/auth"
)

type ctxKey string

const claimsCtxKey ctxKey = "auth_claims"

func ClaimsFromContext(ctx context.Context) (*auth.Claims, bool) {
	c, ok := ctx.Value(claimsCtxKey).(*auth.Claims)
	return c, ok
}

// CORSMiddleware allows cross-origin requests for web admin dashboards during dev or multi-domain deployment.
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Device-ID, X-App-Version")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// AuthMiddleware verifies the Bearer access token and attaches claims to context.
func AuthMiddleware(tm *auth.TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hdr := r.Header.Get("Authorization")
			if !strings.HasPrefix(hdr, "Bearer ") {
				WriteErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid Authorization header")
				return
			}
			raw := strings.TrimSpace(strings.TrimPrefix(hdr, "Bearer "))
			claims, err := tm.Parse(raw, "access")
			if err != nil {
				WriteErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired access token")
				return
			}
			ctx := context.WithValue(r.Context(), claimsCtxKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRoles restricts route access to specific user roles.
func RequireRoles(allowed ...string) func(http.Handler) http.Handler {
	set := make(map[string]bool, len(allowed))
	for _, r := range allowed {
		set[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				WriteErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
				return
			}
			if !set[claims.Role] {
				WriteErr(w, http.StatusForbidden, "FORBIDDEN_ROLE", "Role Anda tidak memiliki akses ke endpoint ini")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireMobileDevice checks that X-Device-ID matches the device bound in the token for employees.
func RequireMobileDevice() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				WriteErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
				return
			}
			deviceID := strings.TrimSpace(r.Header.Get("X-Device-ID"))
			if deviceID == "" {
				WriteErr(w, http.StatusBadRequest, "MISSING_DEVICE_ID", "Header X-Device-ID wajib dikirim dari aplikasi Android")
				return
			}
			if claims.Role == "EMPLOYEE" && claims.DeviceID != "" && claims.DeviceID != deviceID {
				WriteErr(w, http.StatusForbidden, "DEVICE_MISMATCH", "Akun ini terdaftar pada perangkat lain. Hubungi HR untuk reset perangkat.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
