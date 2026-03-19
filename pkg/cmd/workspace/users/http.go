package users

import (
	"fmt"
	"net/url"

	"github.com/kognitos/kog-cli/api"
)

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func listWorkspaceUsers(client *api.RESTClient, orgID, wsID, filter, orderBy string) ([]User, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/users", orgID, wsID)

	params := url.Values{}
	if filter != "" {
		params.Set("filter", filter)
	}
	if orderBy != "" {
		params.Set("orderBy", orderBy)
	}

	var result []User
	if err := client.Get(path, params, &result); err != nil {
		return nil, err
	}
	return result, nil
}
