package create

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

type createEventRequest struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func createEvent(client *api.RESTClient, orgID, wsID, autoID, runID, agentID, message string) (*Event, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/runs/%s/agents/%s/events",
		orgID, wsID, autoID, runID, agentID)

	body := createEventRequest{
		Type:    "user_message",
		Message: message,
	}

	var result Event
	if err := client.Post(path, body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
