package connections

import (
	"github.com/openfga/go-sdk/client"
	"moodo/internal/config"
)

func NewOpenFGA(cfg *config.OpenFGAConfig) (*client.OpenFgaClient, error) {
	configuration := &client.ClientConfiguration{
		ApiUrl: cfg.URL,
	}
	
	return client.NewSdkClient(configuration)
}
