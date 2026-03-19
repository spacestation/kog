package metadata

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/kognitos/kog-cli/api"
)

func getMetadata(httpClient *http.Client, baseURL, orgID, fileID string) (map[string]interface{}, error) {
	client := api.NewClient(httpClient, baseURL)
	path := fmt.Sprintf("/organizations/%s/files/%s/metadata", orgID, fileID)

	var result map[string]interface{}
	if err := client.Get(path, url.Values{}, &result); err != nil {
		return nil, err
	}

	return result, nil
}
