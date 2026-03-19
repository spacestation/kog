package get

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Run struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	StartedAt string `json:"started_at,omitempty"`
	EndedAt   string `json:"ended_at,omitempty"`
}

func getRun(client *api.RESTClient, orgID, wsID, autoID, runID string) (*Run, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/runs/%s", orgID, wsID, autoID, runID)

	var result Run
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func isTerminalState(status string) bool {
	switch status {
	case "completed", "failed", "cancelled", "archived":
		return true
	}
	return false
}
