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

	machines, err := appClient.ListRobots(ctx, "up90e94r9k")
	if err != nil {
		logger.Fatal(err)
	}
	for _, machine := range machines {
		machineId := machine.ID
		fmt.Printf("robots: %s (%s)\n", machine.Name, machineId)

		parts, err := appClient.GetRobotParts(ctx, machineId)
			if err != nil {
			logger.Fatal(err)
		}
		for _, part := range parts {
			fmt.Printf("\tpart: %s (%s)\n", part.Name, part.ID)
			
			limit := 5
			partLogs, _, err := appClient.GetRobotPartLogs(ctx, part.ID, &app.GetRobotPartLogsOptions{
				Limit: &limit,
			},)
			if err != nil {
				logger.Warnf("Could not get logs for %s: %v", part.Name, (err))
			}
			for _, partLog := range partLogs {
				fmt.Printf("\t\tlog: %s (%s)\n", partLog.Message)
			}
		}
	}
}