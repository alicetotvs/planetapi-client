package planet

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const defaultPlanetManagementServerURL = "http://localhost:8080/api/v1"

// NewPlanetManagement creates a Planet API client using PLANET_API_URL or the
// local development server. Options can override the default URL and HTTP client.
func NewPlanetManagement(opts ...ClientOption) (*ClientWithResponses, error) {
	server, err := planetManagementServerURL()
	if err != nil {
		return nil, err
	}
	defaultOpts := []ClientOption{
		WithHTTPClient(&http.Client{Timeout: 1 * time.Second}),
	}
	return NewClientWithResponses(server, append(defaultOpts, opts...)...)
}

func planetManagementServerURL() (string, error) {
	server := os.Getenv("PLANET_API_URL")
	if server == "" {
		server = defaultPlanetManagementServerURL
	}
	parsed, err := url.Parse(server)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("PLANET_API_URL must be an absolute HTTP(S) URL, got %q", server)
	}
	return strings.TrimRight(fmt.Sprintf("%s://%s%s", parsed.Scheme, parsed.Host, parsed.EscapedPath()), "/"), nil
}
