package triggers

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Trigger struct {
	TriggerID    string            `json:"trigger_id"`
	Automation   string            `json:"automation"`
	InputMapping map[string]string `json:"input_mapping"`
	PhaseType    string            `json:"phase_type"`
	PhaseSubType string            `json:"phase_sub_type"`
	IsActive     bool              `json:"is_active"`
}

func listTriggers(client *api.RESTClient, orgID, wsID, autoID string) ([]Trigger, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/triggers", orgID, wsID, autoID)
	var result []Trigger
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
