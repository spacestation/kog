package deleteschedule

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

func deleteSchedule(client *api.RESTClient, orgID, wsID, autoID string) error {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/schedule", orgID, wsID, autoID)
	return client.Delete(path, nil)
}
