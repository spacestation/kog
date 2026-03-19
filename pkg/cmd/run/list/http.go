package list

import (
	"fmt"
	"net/url"

	"github.com/kognitos/kog-cli/api"
)

type Run struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

func listRuns(client *api.RESTClient, orgID, wsID, autoID, filter string, limit int) ([]Run, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/runs", orgID, wsID, autoID)

	params := url.Values{}
	if filter != "" {
		params.Set("filter", filter)
	}
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}

	var result []Run
	if err := client.Get(path, params, &result); err != nil {
		return nil, err
	}
	return result, nil
}
