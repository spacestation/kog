package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
)

type RESTClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewClient(httpClient *http.Client, baseURL string) *RESTClient {
	return &RESTClient{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (HTTP %d): %s", e.StatusCode, e.Message)
}

func (c *RESTClient) Get(path string, params url.Values, result interface{}) error {
	u := c.baseURL + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return err
	}
	return c.do(req, result)
}

func (c *RESTClient) Post(path string, body interface{}, result interface{}) error {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(data)
	}
	req, err := http.NewRequest("POST", c.baseURL+path, bodyReader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.do(req, result)
}

func (c *RESTClient) Delete(path string, result interface{}) error {
	req, err := http.NewRequest("DELETE", c.baseURL+path, nil)
	if err != nil {
		return err
	}
	return c.do(req, result)
}

func (c *RESTClient) Do(req *http.Request) (*http.Response, error) {
	return c.httpClient.Do(req)
}

func (c *RESTClient) BaseURL() string {
	return c.baseURL
}

func (c *RESTClient) do(req *http.Request, result interface{}) error {
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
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
		return &APIError{StatusCode: resp.StatusCode, Message: msg}
	}

	if result != nil {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read response: %w", err)
		}
		if err := decodeResult(body, result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}
	return nil
}

// decodeResult handles API responses that may wrap arrays in objects.
// If result is a pointer to a slice and the JSON is an object, it finds
// the first array field in the object and decodes that into result.
func decodeResult(data []byte, result interface{}) error {
	// Try direct decode first.
	if err := json.Unmarshal(data, result); err == nil {
		return nil
	}

	// If result is *[]T and the response is an object, unwrap.
	rv := reflect.ValueOf(result)
	if rv.Kind() == reflect.Ptr && rv.Elem().Kind() == reflect.Slice {
		var wrapper map[string]json.RawMessage
		if err := json.Unmarshal(data, &wrapper); err != nil {
			return json.Unmarshal(data, result) // fall back to original error
		}
		for _, v := range wrapper {
			// Find the first value that is a JSON array.
			trimmed := bytes.TrimSpace(v)
			if len(trimmed) > 0 && trimmed[0] == '[' {
				return json.Unmarshal(v, result)
			}
		}
	}

	// Final fallback: direct unmarshal (will return the original error).
	return json.Unmarshal(data, result)
}

// AuthTransport injects the Authorization header.
type AuthTransport struct {
	Token     string
	Transport http.RoundTripper
}

func (t *AuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	req2.Header.Set("Authorization", "Bearer "+t.Token)
	base := t.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req2)
}
