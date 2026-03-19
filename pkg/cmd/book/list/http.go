package list

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Book struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

func fetchBooks(client *api.RESTClient, latest bool, workspace string) ([]Book, error) {
	var path string
	if workspace != "" {
		path = fmt.Sprintf("/workspaces/%s/books", workspace)
	} else if latest {
		path = "/books:latest"
	} else {
		path = "/books"
	}

	var result []Book
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
