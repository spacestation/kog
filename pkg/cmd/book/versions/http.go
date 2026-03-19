package versions

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type BookVersion struct {
	Version   string `json:"version"`
	CreatedAt string `json:"createdAt"`
}

func fetchVersions(client *api.RESTClient, name string) ([]BookVersion, error) {
	path := fmt.Sprintf("/books/%s/versions", name)

	var result []BookVersion
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
