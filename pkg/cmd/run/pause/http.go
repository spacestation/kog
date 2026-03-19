package pause

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type pauseRequest struct {
	Reason string `json:"reason,omitempty"`
}

func pauseRun(client *api.RESTClient, orgID, wsID, autoID, runID, reason string) error {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/runs/%s:pause", orgID, wsID, autoID, runID)

	body := &pauseRequest{Reason: reason}
	return client.Post(path, body, nil)
}
