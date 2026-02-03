package infrastructure

import (
	"context"
	"encoding/json"
	"moodo/internal/config"
	"moodo/internal/pkg/utils"
	"os"

	openfga "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"

	_ "embed"
)

func NewOpenFGA(cfg *config.OpenFGAConfig) (*client.OpenFgaClient, error) {
	configuration := &client.ClientConfiguration{
		ApiUrl:  cfg.URL,
		StoreId: cfg.Store.ID,
	}

	client, err := client.NewSdkClient(configuration)
	if err != nil {
		return nil, err
	}

	if err := MigrationOpenFGA(client); err != nil {
		return nil, err
	}

	return client, nil
}

func MigrationOpenFGA(client *client.OpenFgaClient) error {
	root := utils.RootPath()
	modelFGA := root + "/fga/model.json"
	readFile, err := os.ReadFile(modelFGA)

	if err != nil {
		return err
	}

	var body openfga.WriteAuthorizationModelRequest
	if err := json.Unmarshal([]byte(readFile), &body); err != nil {
		return err
	}

	_, err = client.WriteAuthorizationModel(context.Background()).Body(body).Execute()
	if err != nil {
		return err
	}

	return nil
}
