package archive

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

func archiveRun(client *api.RESTClient, orgID, wsID, autoID, runID string) error {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/runs/%s:archive", orgID, wsID, autoID, runID)

	return client.Post(path, nil, nil)
}
