package download

import (
	"fmt"
	"io"
	"net/http"
)

func downloadFile(httpClient *http.Client, baseURL, orgID, fileID string, w io.Writer) error {
	url := fmt.Sprintf("%s/organizations/%s/files/%s:download", baseURL, orgID, fileID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := httpClient.Do(req)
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
		return fmt.Errorf("download failed (HTTP %d): %s", resp.StatusCode, msg)
	}

	if _, err := io.Copy(w, resp.Body); err != nil {
		return fmt.Errorf("failed to write response: %w", err)
	}

	return nil
}
