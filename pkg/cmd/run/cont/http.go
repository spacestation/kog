package cont

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

func continueRun(client *api.RESTClient, orgID, wsID, autoID, runID string) error {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/runs/%s:continue", orgID, wsID, autoID, runID)

	return client.Post(path, nil, nil)
}
