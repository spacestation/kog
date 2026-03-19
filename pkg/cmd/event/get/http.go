package get

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Event struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
	Message   string `json:"message,omitempty"`
}

func getEvent(client *api.RESTClient, orgID, wsID, autoID, runID, agentID, eventID string) (*Event, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/runs/%s/agents/%s/events/%s",
		orgID, wsID, autoID, runID, agentID, eventID)

	var result Event
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
