package users

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/kognitos/kog-cli/api"
)

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func fetchUsers(httpClient *http.Client, baseURL, orgID, filter, orderBy string, limit int) ([]User, error) {
	client := api.NewClient(httpClient, baseURL)

	params := url.Values{}
	if filter != "" {
		params.Set("filter", filter)
	}
	if orderBy != "" {
		params.Set("order_by", orderBy)
	}
	if limit > 0 {
		params.Set("page_size", strconv.Itoa(limit))
	}

	var result []User
	path := fmt.Sprintf("/organizations/%s/users", orgID)
	err := client.Get(path, params, &result)
	return result, err
}
