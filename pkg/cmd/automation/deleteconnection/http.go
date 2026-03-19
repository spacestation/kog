package deleteconnection

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type AffectedAutomation struct {
	AutomationID string `json:"automation_id"`
	DisplayName  string `json:"display_name"`
}

type DeleteConnectionResponse struct {
	AffectedAutomations []AffectedAutomation `json:"affected_automations"`
}

func deleteConnection(client *api.RESTClient, orgID, wsID, connectionID string) (*DeleteConnectionResponse, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations:deleteConnection?connection_id=%s", orgID, wsID, connectionID)
	var result DeleteConnectionResponse
	if err := client.Delete(path, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
