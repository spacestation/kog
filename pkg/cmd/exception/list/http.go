package list

import (
	"fmt"
	"net/url"

	"github.com/kognitos/kog-cli/api"
)

type Exception struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Status       string `json:"status"`
	AutomationID string `json:"automation_id"`
	CreatedAt    string `json:"created_at"`
}

func listExceptions(client *api.RESTClient, orgID, wsID, filter string, limit int) ([]Exception, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/exceptions", orgID, wsID)

	params := url.Values{}
	if filter != "" {
		params.Set("filter", filter)
	}
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}

	var result []Exception
	if err := client.Get(path, params, &result); err != nil {
		return nil, err
	}
	return result, nil
}
