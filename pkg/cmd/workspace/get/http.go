package get

import (
	"fmt"
	"net/url"

	"github.com/kognitos/kog-cli/api"
)

type Workspace struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func getWorkspace(client *api.RESTClient, orgID, wsID string) (*Workspace, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s", orgID, wsID)

	var result Workspace
	if err := client.Get(path, url.Values{}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
