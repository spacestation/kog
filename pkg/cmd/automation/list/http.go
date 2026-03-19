package list

import (
	"fmt"
	"net/url"

	"github.com/kognitos/kog-cli/api"
)

type Automation struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	CreateTime string `json:"create_time"`
}

func listAutomations(client *api.RESTClient, orgID, wsID, filter string) ([]Automation, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations", orgID, wsID)

	params := url.Values{}
	if filter != "" {
		params.Set("filter", filter)
	}

	var result []Automation
	if err := client.Get(path, params, &result); err != nil {
		return nil, err
	}
	return result, nil
}
