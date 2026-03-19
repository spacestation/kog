package stream

import (
	"bufio"
	"fmt"
	"io"
	"net/http"

	"github.com/kognitos/kog-cli/api"
)

func streamEvents(client *api.RESTClient, out io.Writer, orgID, wsID, autoID, runID, agentID string) error {
	path := fmt.Sprintf("/organizations/%s/workspaces/%s/automations/%s/runs/%s/agents/%s/events:stream",
		orgID, wsID, autoID, runID, agentID)

	req, err := http.NewRequest("GET", client.BaseURL()+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/x-ndjson")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		msg := string(body)
		if msg == "" {
			msg = resp.Status
		}
		return &api.APIError{StatusCode: resp.StatusCode, Message: msg}
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		fmt.Fprintln(out, scanner.Text())
	}
	return scanner.Err()
}
