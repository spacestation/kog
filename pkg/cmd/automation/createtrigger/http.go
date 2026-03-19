package createtrigger

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type CreateTriggerRequest struct {
	TriggerID    string `json:"trigger_id"`
	PhaseType    string `json:"phase_type"`
	PhaseSubType string `json:"phase_sub_type,omitempty"`
}

type Trigger struct {
	TriggerID    string            `json:"trigger_id"`
	Automation   string            `json:"automation"`
	InputMapping map[string]string `json:"input_mapping"`
	PhaseType    string            `json:"phase_type"`
	PhaseSubType string            `json:"phase_sub_type"`
	IsActive     bool              `json:"is_active"`
}

func createTrigger(client *api.RESTClient, orgID, wsID, autoID string, req CreateTriggerRequest) (*Trigger, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/triggers", orgID, wsID, autoID)
	var result Trigger
	if err := client.Post(path, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
