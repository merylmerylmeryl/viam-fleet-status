package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"go.viam.com/rdk/app"
	"go.viam.com/rdk/logging"
)

func main() {
	logger := logging.NewLogger("fleet-status")
	ctx := context.Background()

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	apiKey := os.Getenv("VIAM_API_KEY")
	apiKeyID := os.Getenv("VIAM_API_KEY_ID")
	viamLocationID := os.Getenv("VIAM_LOCATION_ID")

	if apiKey == "" || apiKeyID == "" || viamLocationID == "" {
		logger.Fatal("set VIAM_API_KEY and VIAM_API_KEY_ID and VIAM_LOCATION_ID")
	}

	viamClient, err := app.CreateViamClientWithAPIKey(ctx, app.Options{}, apiKey, apiKeyID, logger)
	if err != nil {
		logger.Fatal(err)
	}
	defer func() {
		if err := viamClient.Close(); err != nil {
			logger.Warn(err)
		}
	}()

	appClient := viamClient.AppClient()

	machines, err := appClient.ListRobots(ctx, viamLocationID)
	if err != nil {
		logger.Fatal(err)
	}

	_, _ = fmt.Fprintln(w, "MACHINE\tPART\tSTATUS")

	if len(machines) == 0 {
		_, _ = fmt.Fprintln(w, "0 machines found.")
	}

	for _, machine := range machines {

		parts, err := appClient.GetRobotParts(ctx, machine.ID)
		if err != nil {
			logger.Warnf("Could not get robot parts for %s: %v", machine.Name, err)
			continue
		}
		for _, part := range parts {
			limit := 5
			partLogs, _, err := appClient.GetRobotPartLogs(ctx, part.ID, &app.GetRobotPartLogsOptions{
				Limit: &limit,
			})
			if err != nil {
				logger.Warnf("Could not get logs for %s: %v", part.Name, err)
				continue
			}

			for _, partLog := range partLogs {
				_, _ = fmt.Fprintf(w, "%s\t%s\t%s\n", machine.Name, part.Name, partLog.Message)
			}
		}
	}
	if err := w.Flush(); err != nil {
		logger.Fatal(err)
	}
}
