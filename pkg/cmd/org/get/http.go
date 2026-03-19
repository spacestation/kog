package get

import (
	"fmt"
	"net/http"

	"github.com/kognitos/kog-cli/api"
)

type OrganizationDetail struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
}

func fetchOrganization(httpClient *http.Client, baseURL, orgID string) (*OrganizationDetail, error) {
	client := api.NewClient(httpClient, baseURL)
	var result OrganizationDetail
	path := fmt.Sprintf("/organizations/%s", orgID)
	err := client.Get(path, nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
