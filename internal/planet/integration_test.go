//go:build integration

package planet

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestValidRequestsReachHandlers(t *testing.T) {
	client := integrationClient(t)
	id := PlanetId(uuid.MustParse("018f0000-0000-7000-8000-000000000001"))
	ctx := context.Background()

	t.Run("list planets", func(t *testing.T) {
		response, err := client.ListPlanets(ctx, &ListPlanetsParams{})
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
		response, err := client.CreatePlanet(ctx, PlanetWrite{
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
		response, err := client.GetPlanet(ctx, id)
		if err != nil {
			t.Fatalf("get planet: %v", err)
		}
		if response.StatusCode() != http.StatusOK || response.JSON200 == nil {
			t.Fatalf("response = %d %s, want HTTP 200 with a planet", response.StatusCode(), response.Body)
		}
		assertDefaultPlanet(t, *response.JSON200)
	})

	t.Run("replace planet", func(t *testing.T) {
		response, err := client.ReplacePlanet(ctx, id, PlanetWrite{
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
		response, err := client.DeletePlanet(ctx, id)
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
		response, err := client.GetPlanet(ctx, id)
		if err != nil {
			t.Fatalf("get planet: %v", err)
		}
		if response.StatusCode() != http.StatusNotFound || response.JSON404 == nil {
			t.Fatalf("response = %d %s, want HTTP 404 with a documented error", response.StatusCode(), response.Body)
		}
		assertNotFoundError(t, *response.JSON404)
	})

	t.Run("replace planet", func(t *testing.T) {
		response, err := client.ReplacePlanet(ctx, id, PlanetWrite{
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
		response, err := client.DeletePlanet(ctx, id)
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
	client := integrationClient(t)
	ctx := context.Background()

	tests := []struct {
		name string
		call func(context.Context, *typedClient) (int, []byte, error)
	}{
		{
			name: "invalid list query",
			call: func(ctx context.Context, client *typedClient) (int, []byte, error) {
				limit := 0
				response, err := client.ListPlanets(ctx, &ListPlanetsParams{Limit: &limit})
				if err != nil {
					return 0, nil, err
				}
				return response.StatusCode(), response.Body, nil
			},
		},
		{
			name: "missing required create property",
			call: func(ctx context.Context, client *typedClient) (int, []byte, error) {
				body := `{"diameter":1}`
				return doRequestWithBody(ctx, client, body)
			},
		},
		{
			name: "invalid planet ID",
			call: func(ctx context.Context, client *typedClient) (int, []byte, error) {
				id := PlanetId(uuid.MustParse("018f0000-0000-4000-8000-000000000001"))
				response, err := client.GetPlanet(ctx, id)
				if err != nil {
					return 0, nil, err
				}
				return response.StatusCode(), response.Body, nil
			},
		},
		{
			name: "invalid create property type",
			call: func(ctx context.Context, client *typedClient) (int, []byte, error) {
				body := `{"diameter":"not-an-integer","distanceFromSun":123}`
				return doRequestWithBody(ctx, client, body)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body, err := tt.call(ctx, client)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", status, http.StatusBadRequest)
			}
			var apiError Error
			if err := json.Unmarshal(body, &apiError); err != nil {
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

func doRequestWithBody(ctx context.Context, client *typedClient, body string) (int, []byte, error) {
	request, err := newCreatePlanetRequestWithBody(client.Server, "application/json", strings.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	response, err := client.Client.Do(request.WithContext(ctx))
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, nil, err
	}
	return response.StatusCode, responseBody, nil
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

func integrationClient(t *testing.T) *typedClient {
	t.Helper()
	client, err := newPlanetManagement()
	if err != nil {
		t.Fatalf("create API client: %v", err)
	}
	return client
}
