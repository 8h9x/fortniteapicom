package fortniteapicom

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type response struct {
	Status int             `json:"status"`
	Data   json.RawMessage `json:"data"`
	Error  string          `json:"error"`
}

func decodeResponse[T any](req *http.Request, resp *http.Response, out *T) error {
	var res response
	decodeErr := json.NewDecoder(resp.Body).Decode(&res)
	status := resp.StatusCode

	if status >= 200 && status < 300 {
		if decodeErr != nil {
			return fmt.Errorf("decode response: %w", decodeErr)
		}
		status = res.Status
		if status == 0 {
			return errors.New("missing response status")
		}
	}

	if status < 200 || status >= 300 {
		message := res.Error
		if decodeErr != nil || message == "" {
			message = http.StatusText(status)
			if message == "" {
				message = "request failed"
			}
		}
		return &APIError{
			Method:  req.Method,
			Path:    req.URL.Path,
			Status:  status,
			Message: message,
		}
	}

	if len(res.Data) == 0 || string(res.Data) == "null" {
		return errors.New("empty response data")
	}
	if err := json.Unmarshal(res.Data, out); err != nil {
		return fmt.Errorf("decode response data: %w", err)
	}
	return nil
}
