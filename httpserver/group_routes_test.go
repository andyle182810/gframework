package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/andyle182810/gframework/httpserver"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
)

const (
	allowedOrigin = "https://app.example.com"
	itemsPath     = "/api/items"
)

func newForbiddingAPIServer(t *testing.T, cfg *httpserver.Config) (*httpserver.Server, *atomic.Bool) {
	t.Helper()

	srv := newServer(t, cfg)

	var ran atomic.Bool

	api := srv.Root.Group("/api", func(_ echo.HandlerFunc) echo.HandlerFunc {
		return func(_ *echo.Context) error {
			ran.Store(true)

			return echo.ErrForbidden
		}
	})

	api.POST("/items", func(c *echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	return srv, &ran
}

func TestGroupAutoRegister404Routes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		autoRegister bool
		method       string
		path         string
		wantCode     int
		wantRan      bool
	}{
		{
			name:         "1_default_wrong_method_is_405_without_group_middleware",
			autoRegister: false,
			method:       http.MethodGet,
			path:         itemsPath,
			wantCode:     http.StatusMethodNotAllowed,
			wantRan:      false,
		},
		{
			name:         "2_default_unknown_path_is_404_without_group_middleware",
			autoRegister: false,
			method:       http.MethodGet,
			path:         "/api/unknown",
			wantCode:     http.StatusNotFound,
			wantRan:      false,
		},
		{
			name:         "3_default_known_route_runs_group_middleware",
			autoRegister: false,
			method:       http.MethodPost,
			path:         itemsPath,
			wantCode:     http.StatusForbidden,
			wantRan:      true,
		},
		{
			name:         "4_auto_register_wrong_method_runs_group_middleware",
			autoRegister: true,
			method:       http.MethodGet,
			path:         itemsPath,
			wantCode:     http.StatusForbidden,
			wantRan:      true,
		},
		{
			name:         "5_auto_register_unknown_path_runs_group_middleware",
			autoRegister: true,
			method:       http.MethodGet,
			path:         "/api/unknown",
			wantCode:     http.StatusForbidden,
			wantRan:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv, ran := newForbiddingAPIServer(t, &httpserver.Config{ //nolint:exhaustruct
				GroupAutoRegister404Routes: tt.autoRegister,
			})

			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			rec := httptest.NewRecorder()
			srv.Echo.ServeHTTP(rec, req)

			require.Equal(t, tt.wantCode, rec.Code)
			require.Equal(t, tt.wantRan, ran.Load())
		})
	}
}

func TestGroupAutoRegister404Routes_CorsPreflight(t *testing.T) {
	t.Parallel()

	t.Run("6_default_cors_preflight_carries_allow_origin", func(t *testing.T) {
		t.Parallel()

		srv, _ := newForbiddingAPIServer(t, &httpserver.Config{ //nolint:exhaustruct
			EnableCors:   true,
			AllowOrigins: []string{allowedOrigin},
		})

		req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, itemsPath, nil)
		req.Header.Set(echo.HeaderOrigin, allowedOrigin)
		req.Header.Set(echo.HeaderAccessControlRequestMethod, http.MethodPost)

		rec := httptest.NewRecorder()
		srv.Echo.ServeHTTP(rec, req)

		require.Equal(t, allowedOrigin, rec.Header().Get(echo.HeaderAccessControlAllowOrigin))
	})
}
