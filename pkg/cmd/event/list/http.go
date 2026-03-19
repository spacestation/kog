package list

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Event struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
}

func listEvents(client *api.RESTClient, orgID, wsID, autoID, runID, agentID string) ([]Event, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/runs/%s/agents/%s/events",
		orgID, wsID, autoID, runID, agentID)

	var result []Event
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
