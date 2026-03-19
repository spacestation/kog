package list

import (
	"fmt"
	"net/url"
	"path"
	"strconv"

	"github.com/kognitos/kog-cli/api"
)

type Workspace struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	CreateTime  string `json:"create_time"`
	UpdateTime  string `json:"update_time"`
}

// ID extracts the workspace ID from the resource name.
func (w *Workspace) ID() string {
	return path.Base(w.Name)
}

func listWorkspaces(client *api.RESTClient, orgID, filter string, limit int) ([]Workspace, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces", orgID)

	params := url.Values{}
	if filter != "" {
		params.Set("filter", filter)
	}
	if limit > 0 {
		params.Set("page_size", strconv.Itoa(limit))
	}

	var result []Workspace
	if err := client.Get(path, params, &result); err != nil {
		return nil, err
	}
	return result, nil
}
