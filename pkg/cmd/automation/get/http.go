package get

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Automation struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func getAutomation(client *api.RESTClient, orgID, wsID, autoID string) (*Automation, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s", orgID, wsID, autoID)
	var result Automation
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
