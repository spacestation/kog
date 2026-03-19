package get

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Book struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func getBook(client *api.RESTClient, name, version string) (*Book, error) {
	path := fmt.Sprintf("/books/%s/%s", name, version)

	var result Book
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
