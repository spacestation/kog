package estimates

import (
	"fmt"
	"net/url"

	"github.com/kognitos/kog-cli/api"
)

func queryAutomationEstimates(client *api.RESTClient, orgID string) (interface{}, error) {
	path := fmt.Sprintf("/organizations/%s/dashboards:queryAutomationEstimates", orgID)

	var result interface{}
	if err := client.Get(path, url.Values{}, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func configureAutomationEstimates(client *api.RESTClient, orgID, workspaceID string, body interface{}) (interface{}, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/dashboards:configureAutomationEstimates", orgID, workspaceID)

	var result interface{}
	if err := client.Post(path, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}
