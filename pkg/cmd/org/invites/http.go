package invites

import (
	"fmt"

	"github.com/kognitos/kog-cli/api"
)

type UserInvitation struct {
	Email        string `json:"email"`
	InvitationID string `json:"invitation_id"`
}

func listInvites(client *api.RESTClient, orgID string) ([]UserInvitation, error) {
	path := fmt.Sprintf("/organizations/%s/invites", orgID)
	var result []UserInvitation
	if err := client.Get(path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
