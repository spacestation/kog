package concepts

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Concept struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func fetchConcepts(client *api.RESTClient, name, version string) ([]Concept, error) {
	path := fmt.Sprintf("/books/%s/%s/concepts", name, version)

	var result []Concept
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
