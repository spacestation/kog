package invitations

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type Invitation struct {
	Name                 string   `json:"name"`
	OrgDisplayName       string   `json:"organization_display_name"`
	WorkspaceID          string   `json:"workspace_id"`
	WorkspaceDisplayName string   `json:"workspace_display_name"`
	Roles                []string `json:"roles"`
	IsAccepted           bool     `json:"is_accepted"`
}

func getInvitation(client *api.RESTClient, orgID, invitationID string) (*Invitation, error) {
	path := fmt.Sprintf("/organizations/%s/invitations/%s", orgID, invitationID)
	var result Invitation
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
