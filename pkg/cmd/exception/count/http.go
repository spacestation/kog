package count

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type GroupCount struct {
	Group string `json:"group"`
	Count int    `json:"count"`
}

type AutomationCount struct {
	AutomationID string `json:"automation_id"`
	Count        int    `json:"count"`
}

func countByGroup(client *api.RESTClient, orgID, wsID string) ([]GroupCount, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/exceptions:countByGroup", orgID, wsID)
	var result []GroupCount
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func countByAutomation(client *api.RESTClient, orgID, wsID string) ([]AutomationCount, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/exceptions:countByAutomation", orgID, wsID)
	var result []AutomationCount
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
