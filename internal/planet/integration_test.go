//go:build integration

package planet

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

const defaultIntegrationServer = "http://localhost:8080/api/v1"

func TestValidRequestsReachHandlers(t *testing.T) {
	client := integrationClient(t)
	id := PlanetId(uuid.MustParse("018f0000-0000-7000-8000-000000000001"))
	ctx := context.Background()

	t.Run("list planets", func(t *testing.T) {
		response, err := client.ListPlanetsWithResponse(ctx, &ListPlanetsParams{})
		if err != nil {
			t.Fatalf("list planets: %v", err)
		}
		if response.StatusCode() != http.StatusOK || response.JSON200 == nil {
			t.Fatalf("response = %d %s, want HTTP 200 with a planet list", response.StatusCode(), response.Body)
		}
		if len(response.JSON200.Items) != 1 {
			t.Fatalf("items = %d, want 1", len(response.JSON200.Items))
		}
		assertDefaultPlanet(t, response.JSON200.Items[0])
		if got := response.JSON200.Pagination; got.Limit != 10 || got.Offset != 0 || got.Total != 1 {
			t.Errorf("pagination = %+v, want limit 10, offset 0, total 1", got)
		}
	})

	t.Run("create planet", func(t *testing.T) {
		response, err := client.CreatePlanetWithResponse(ctx, PlanetWrite{
			Diameter:        1,
			DistanceFromSun: 0,
		})
		if err != nil {
			t.Fatalf("create planet: %v", err)
		}
		if response.StatusCode() != http.StatusCreated || response.JSON201 == nil {
			t.Fatalf("response = %d %s, want HTTP 201 with a planet", response.StatusCode(), response.Body)
		}
		assertDefaultPlanet(t, *response.JSON201)
		if location := response.HTTPResponse.Header.Get("Location"); location == "" {
			t.Error("create response is missing Location header")
		} else if !strings.HasPrefix(location, "/api/v1/planets/") {
			t.Errorf("Location = %q, want prefix /api/v1/planets/", location)
		}
	})

	t.Run("get planet", func(t *testing.T) {
		response, err := client.GetPlanetWithResponse(ctx, id)
		if err != nil {
			t.Fatalf("get planet: %v", err)
		}
		if response.StatusCode() != http.StatusOK || response.JSON200 == nil {
			t.Fatalf("response = %d %s, want HTTP 200 with a planet", response.StatusCode(), response.Body)
		}
		assertDefaultPlanet(t, *response.JSON200)
	})

	t.Run("replace planet", func(t *testing.T) {
		response, err := client.ReplacePlanetWithResponse(ctx, id, PlanetWrite{
			Diameter:        1,
			DistanceFromSun: 0,
		})
		if err != nil {
			t.Fatalf("replace planet: %v", err)
		}
		if response.StatusCode() != http.StatusOK || response.JSON200 == nil {
			t.Fatalf("response = %d %s, want HTTP 200 with a planet", response.StatusCode(), response.Body)
		}
		assertDefaultPlanet(t, *response.JSON200)
	})

	t.Run("delete planet", func(t *testing.T) {
		response, err := client.DeletePlanetWithResponse(ctx, id)
		if err != nil {
			t.Fatalf("delete planet: %v", err)
		}
		if response.StatusCode() != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", response.StatusCode(), http.StatusNoContent)
		}
	})
}

func TestNotFoundResponses(t *testing.T) {
	client := integrationClient(t)
	id := PlanetId(uuid.MustParse("f8f4A0BB-C1Ae-7D98-baAC-bf1AEb4eabB6"))
	ctx := context.Background()

	t.Run("get planet", func(t *testing.T) {
		response, err := client.GetPlanetWithResponse(ctx, id)
		if err != nil {
			t.Fatalf("get planet: %v", err)
		}
		if response.StatusCode() != http.StatusNotFound || response.JSON404 == nil {
			t.Fatalf("response = %d %s, want HTTP 404 with a documented error", response.StatusCode(), response.Body)
		}
		assertNotFoundError(t, *response.JSON404)
	})

	t.Run("replace planet", func(t *testing.T) {
		response, err := client.ReplacePlanetWithResponse(ctx, id, PlanetWrite{
			Diameter:        1,
			DistanceFromSun: 0,
		})
		if err != nil {
			t.Fatalf("replace planet: %v", err)
		}
		if response.StatusCode() != http.StatusNotFound || response.JSON404 == nil {
			t.Fatalf("response = %d %s, want HTTP 404 with a documented error", response.StatusCode(), response.Body)
		}
		assertNotFoundError(t, *response.JSON404)
	})

	t.Run("delete planet", func(t *testing.T) {
		response, err := client.DeletePlanetWithResponse(ctx, id)
		if err != nil {
			t.Fatalf("delete planet: %v", err)
		}
		if response.StatusCode() != http.StatusNotFound || response.JSON404 == nil {
			t.Fatalf("response = %d %s, want HTTP 404 with a documented error", response.StatusCode(), response.Body)
		}
		assertNotFoundError(t, *response.JSON404)
	})
}

func TestInvalidRequestsReturnSchemaError(t *testing.T) {
	baseURL := integrationServerURL(t)
	ctx := context.Background()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{
			name:   "invalid list query",
			method: http.MethodGet,
			path:   "/planets?limit=0",
		},
		{
			name:   "missing required create property",
			method: http.MethodPost,
			path:   "/planets",
			body:   `{"diameter":1}`,
		},
		{
			name:   "invalid planet ID",
			method: http.MethodGet,
			path:   "/planets/not-a-uuid",
		},
		{
			name:   "invalid create property type",
			method: http.MethodPost,
			path:   "/planets",
			body:   `{"diameter":"not-an-integer","distanceFromSun":123}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request, err := http.NewRequestWithContext(ctx, tt.method, baseURL+tt.path, strings.NewReader(tt.body))
			if err != nil {
				t.Fatalf("create request: %v", err)
			}
			if tt.body != "" {
				request.Header.Set("Content-Type", "application/json")
			}

			response, err := (&http.Client{Timeout: 10 * time.Second}).Do(request)
			if err != nil {
				t.Fatalf("send request: %v", err)
			}
			defer response.Body.Close()

			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusBadRequest)
			}

			var apiError Error
			if err := json.NewDecoder(response.Body).Decode(&apiError); err != nil {
				t.Fatalf("decode documented error response: %v", err)
			}
			if apiError.Code != "SCHEMA_ERROR" {
				t.Errorf("error code = %q, want SCHEMA_ERROR", apiError.Code)
			}
			if apiError.Message == "" {
				t.Error("expected a schema validation message")
			}
		})
	}
}

func assertDefaultPlanet(t *testing.T, got Planet) {
	t.Helper()
	if got.Diameter != 12_742_000 {
		t.Errorf("diameter = %d, want 12742000", got.Diameter)
	}
	if got.DistanceFromSun != 149_600_000_000 {
		t.Errorf("distance from sun = %d, want 149600000000", got.DistanceFromSun)
	}
	if got.Composition == nil || *got.Composition != PlanetCompositionRock {
		t.Errorf("composition = %v, want rock", got.Composition)
	}
	if got.AverageSurfaceTemperature == nil || *got.AverageSurfaceTemperature != 15 {
		t.Errorf("average surface temperature = %v, want 15", got.AverageSurfaceTemperature)
	}
}

func assertNotFoundError(t *testing.T, got Error) {
	t.Helper()
	if got.Code != "NOT_FOUND" {
		t.Errorf("error code = %q, want NOT_FOUND", got.Code)
	}
	if got.Message != "No planet exists with the requested ID." {
		t.Errorf("error message = %q, want documented not-found message", got.Message)
	}
}

func integrationClient(t *testing.T) *ClientWithResponses {
	t.Helper()
	client, err := NewClientWithResponses(integrationServerURL(t), WithHTTPClient(&http.Client{
		Timeout: 2 * time.Second,
	}))
	if err != nil {
		t.Fatalf("create API client: %v", err)
	}
	return client
}

func integrationServerURL(t *testing.T) string {
	t.Helper()
	server := os.Getenv("PLANET_API_URL")
	if server == "" {
		server = defaultIntegrationServer
	}
	parsed, err := url.Parse(server)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		t.Fatalf("PLANET_API_URL must be an absolute HTTP(S) URL, got %q", server)
	}
	return strings.TrimRight(fmt.Sprintf("%s://%s%s", parsed.Scheme, parsed.Host, parsed.EscapedPath()), "/")
}
