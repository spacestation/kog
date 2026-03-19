package revisions

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Revision struct {
	ID          string `json:"id"`
	CreatedAt   string `json:"created_at"`
	Description string `json:"description"`
}

func listRevisions(client *api.RESTClient, orgID, wsID, autoID string) ([]Revision, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/revisions", orgID, wsID, autoID)
	var result []Revision
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
