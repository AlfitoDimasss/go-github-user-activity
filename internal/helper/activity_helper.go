package helper

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

func GetUserActivity(username string) ([]byte, error) {
	client := &http.Client{}

	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/users/"+username+"/events", nil)
	if err != nil {
		return nil, errors.New("failed to create new request")
	}

	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("failed to get request")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.New("failed to read response body")
	}

	defer resp.Body.Close()

	return body, nil
}
