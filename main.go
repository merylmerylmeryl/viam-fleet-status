package main

import (
	"context"
	"fmt"
	"os"

	"go.viam.com/rdk/app"
	"go.viam.com/rdk/logging"
)

func main() {
	logger := logging.NewLogger("fleet-status")
	ctx := context.Background()

	apiKey := os.Getenv("VIAM_API_KEY")
	apiKeyID := os.Getenv("VIAM_API_KEY_ID")
	if apiKey == "" || apiKeyID == "" {
		logger.Fatal("set VIAM_API_KEY and VIAM_API_KEY_ID")
	}

	viamClient, err := app.CreateViamClientWithAPIKey(ctx, app.Options{}, apiKey, apiKeyID, logger)
	if err != nil {
		logger.Fatal(err)
	}
	defer viamClient.Close()

	appClient := viamClient.AppClient()

	orgs, err := appClient.ListOrganizations(ctx)
	if err != nil {
		logger.Fatal(err)
	}
	for _, org := range orgs {
		fmt.Printf("org: %s (%s)\n", org.Name, org.ID)
	}
}