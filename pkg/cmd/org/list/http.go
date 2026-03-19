package list

import (
	"net/http"
	"path"

	"github.com/kognitos/kog-cli/api"
)

type Organization struct {
	Name             string `json:"name"`
	Title            string `json:"title"`
	CreateTime       string `json:"create_time"`
	OwnerDisplayName string `json:"owner_display_name"`
	OwnerEmail       string `json:"owner_email"`
}

// ID extracts the org ID from the resource name "organizations/{id}".
func (o *Organization) ID() string {
	return path.Base(o.Name)
}

func fetchOrganizations(httpClient *http.Client, baseURL string) ([]Organization, error) {
	client := api.NewClient(httpClient, baseURL)
	var result []Organization
	err := client.Get("/me/organizations", nil, &result)
	return result, err
}
