package planet

import "testing"

func TestPlanetManagementServerURL(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		want    string
		wantErr bool
	}{
		{
			name: "default",
			want: defaultPlanetManagementServerURL,
		},
		{
			name: "configured URL",
			env:  "https://api.example.test/api/v1/",
			want: "https://api.example.test/api/v1",
		},
		{
			name:    "invalid URL",
			env:     "localhost:8080",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PLANET_API_URL", tt.env)

			got, err := planetManagementServerURL()
			if (err != nil) != tt.wantErr {
				t.Fatalf("planetManagementServerURL() error = %v, wantErr %t", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("planetManagementServerURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewPlanetManagementWithBaseURLOption(t *testing.T) {
	t.Setenv("PLANET_API_URL", "")

	client, err := NewPlanetManagement(WithBaseURL("https://api.example.test/custom"))
	if err != nil {
		t.Fatalf("NewPlanetManagement() error = %v", err)
	}

	generatedClient, ok := client.ClientInterface.(*Client)
	if !ok {
		t.Fatalf("client implementation = %T, want *Client", client.ClientInterface)
	}
	if got, want := generatedClient.Server, "https://api.example.test/custom/"; got != want {
		t.Errorf("client server = %q, want %q", got, want)
	}
}
