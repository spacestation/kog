package connections

import (
	"fmt"
	"net/url"

	"github.com/kognitos/kog-cli/api"
)

type Connection struct {
	Book            string `json:"book"`
	BookVersion     string `json:"book_version"`
	ConnectionAlias string `json:"connection_alias"`
	ConnectionID    string `json:"connection_id"`
	PhaseType       string `json:"phase_type"`
}

func extractCodeConnections(client *api.RESTClient, orgID, wsID, autoID, stage string) ([]Connection, error) {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s:extractCodeConnections", orgID, wsID, autoID)

	params := url.Values{}
	if stage != "" {
		params.Set("filter", fmt.Sprintf("stage = %q", stage))
	}

	var result []Connection
	if err := client.Get(path, params, &result); err != nil {
		return nil, err
	}
	return result, nil
}
