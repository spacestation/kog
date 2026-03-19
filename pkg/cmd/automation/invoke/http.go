package invoke

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type InvokeRequest struct {
	Stage string `json:"stage"`
}

type InvokeResponse struct {
	RunID string `json:"run_id"`
}

func invokeAutomation(client *api.RESTClient, orgID, wsID, autoID, stage string) (*InvokeResponse, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s:invoke", orgID, wsID, autoID)
	body := InvokeRequest{Stage: stage}
	var result InvokeResponse
	if err := client.Post(path, body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
