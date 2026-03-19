package mine

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Workspace struct {
	Name         string `json:"name"`
	Title        string `json:"title"`
	CreateTime   string `json:"create_time"`
	CreatorEmail string `json:"creator_email"`
}

func listMyWorkspaces(client *api.RESTClient, orgID string) ([]Workspace, error) {
	path := fmt.Sprintf("/me/organizations/%s/workspaces", orgID)
	var result []Workspace
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
