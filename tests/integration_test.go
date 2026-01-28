package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ip2country/entities"
	"ip2country/ratelimiter"
	"ip2country/server"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

type testApp struct {
	app     *fiber.App
	limiter ratelimiter.RateLimiter
}

func (ta *testApp) Close() {
	ta.limiter.Close()
}

func setupTestAppWithRateLimit(t *testing.T, rateLimit int) *testApp {
	t.Helper()

	ds := setupTestDataSource(t, testCSVContent)

	rl := ratelimiter.NewMemoryRateLimiter(rateLimit)
	t.Cleanup(func() { rl.Close() })

	app := fiber.New()
	server.SetupRoutes(app, rl, ds)

	return &testApp{app: app, limiter: rl}
}

func setupTestApp(t *testing.T) *testApp {
	return setupTestAppWithRateLimit(t, 100)
}

func TestEndpoints(t *testing.T) {
	ta := setupTestApp(t)

	tests := []struct {
		name           string
		method         string
		url            string
		wantStatusCode int
		wantBody       map[string]string
		wantIpData     *entities.IpData
	}{
		{
			name:           "health_endpoint",
			method:         http.MethodGet,
			url:            "/health",
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "ready_endpoint",
			method:         http.MethodGet,
			url:            "/ready",
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "metrics_endpoint",
			method:         http.MethodGet,
			url:            "/metrics",
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "find_country_success",
			method:         http.MethodGet,
			url:            "/v1/find-country?ip=2.22.233.255",
			wantStatusCode: http.StatusOK,
			wantIpData:     &entities.IpData{Country: "GB", City: "London"},
		},
		{
			name:           "find_country_missing_ip",
			method:         http.MethodGet,
			url:            "/v1/find-country",
			wantStatusCode: http.StatusBadRequest,
			wantBody:       map[string]string{"error": "ip parameter is required"},
		},
		{
			name:           "find_country_not_found",
			method:         http.MethodGet,
			url:            "/v1/find-country?ip=99.99.99.99",
			wantStatusCode: http.StatusNotFound,
			wantBody:       map[string]string{"error": "ip not found"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.url, nil)
			resp, err := ta.app.Test(req)
			require.NoError(t, err)
			require.Equal(t, tt.wantStatusCode, resp.StatusCode)

			if tt.wantBody != nil {
				var result map[string]string
				err = json.NewDecoder(resp.Body).Decode(&result)
				require.NoError(t, err)
				for key, want := range tt.wantBody {
					require.Equal(t, want, result[key])
				}
			}

			if tt.wantIpData != nil {
				var result entities.IpData
				err = json.NewDecoder(resp.Body).Decode(&result)
				require.NoError(t, err)
				require.Equal(t, tt.wantIpData.Country, result.Country)
				require.Equal(t, tt.wantIpData.City, result.City)
			}
		})
	}
}

func TestRateLimiting(t *testing.T) {
	ta := setupTestAppWithRateLimit(t, 2)

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/find-country?ip=2.22.233.255", nil)
		resp, err := ta.app.Test(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/find-country?ip=2.22.233.255", nil)
	resp, err := ta.app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
}
