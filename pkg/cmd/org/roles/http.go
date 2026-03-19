package roles

import (
	"fmt"
	"net/http"

	"github.com/kognitos/kog-cli/api"
)

type Role struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func fetchRoles(httpClient *http.Client, baseURL, orgID string) ([]Role, error) {
	client := api.NewClient(httpClient, baseURL)
	var result []Role
	path := fmt.Sprintf("/organizations/%s/roles", orgID)
	err := client.Get(path, nil, &result)
	return result, err
}
