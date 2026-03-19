package delete

import (
	"fmt"
	"net/http"

	"github.com/kognitos/kog-cli/api"
)

func deleteFile(httpClient *http.Client, baseURL, orgID, fileID string) error {
	client := api.NewClient(httpClient, baseURL)
	path := fmt.Sprintf("/organizations/%s/files/%s", orgID, fileID)

	return client.Delete(path, nil)
}
