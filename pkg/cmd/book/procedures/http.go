package procedures

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Procedure struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func fetchProcedures(client *api.RESTClient, name, version string) ([]Procedure, error) {
	path := fmt.Sprintf("/books/%s/%s/procedures", name, version)

	var result []Procedure
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
