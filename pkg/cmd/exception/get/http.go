package get

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Exception struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Status       string `json:"status"`
	AutomationID string `json:"automation_id"`
	Message      string `json:"message"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

func getException(client *api.RESTClient, orgID, wsID, excID string) (*Exception, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/exceptions/%s", orgID, wsID, excID)
	var result Exception
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
