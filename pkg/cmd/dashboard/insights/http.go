package insights

import (
	"fmt"
	"net/url"

	"github.com/kognitos/kog-cli/api"
)

func queryInsights(client *api.RESTClient, orgID, startTime, endTime, workspaceID, automationID string) (interface{}, error) {
	path := fmt.Sprintf("/organizations/%s/dashboards:queryInsights", orgID)

	params := url.Values{}
	if startTime != "" {
		params.Set("start_time", startTime)
	}
	if endTime != "" {
		params.Set("end_time", endTime)
	}
	if workspaceID != "" {
		params.Set("workspace_id", workspaceID)
	}
	if automationID != "" {
		params.Set("automation_id", automationID)
	}

	var result interface{}
	if err := client.Get(path, params, &result); err != nil {
		return nil, err
	}
	return result, nil
}
