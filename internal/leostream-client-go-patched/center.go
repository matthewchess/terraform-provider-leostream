package leostream

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// GetCenters - Returns list of coffees (no auth required)
func (c *Client) GetCenters() ([]CenterSummary, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/rest/v1/centers", c.HostURL), nil)

	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, nil)
	if err != nil {
		return nil, err
	}

	centers := []CenterSummary{}
	err = json.Unmarshal(body, &centers)
	if err != nil {
		return nil, err
	}

	return centers, nil
}

// GetCenter - Returns specific center (no auth required)
func (c *Client) GetCenter(centerID string) (*Center, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/rest/v1/centers/%s", c.HostURL, centerID), nil)

	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, nil)
	if err != nil {
		return nil, err
	}

	center := Center{}
	err = json.Unmarshal(body, &center)
	if err != nil {
		return nil, err
	}

	return &center, nil
}

// CreateCenter - Create new center
func (c *Client) CreateCenter(center Center, authToken *string) (*CenterStored, error) {
	rb, err := json.Marshal(center)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/rest/v1/centers/amazon", c.HostURL), strings.NewReader(string(rb)))

	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, authToken)
	if err != nil {
		return nil, err
	}

	newCenter := CenterStored{}
	err = json.Unmarshal(body, &newCenter)
	if err != nil {
		return nil, err
	}

	return &newCenter, nil
}

// UpdateCenter - Update existing center
func (c *Client) UpdateCenter(centerID string, center Center, authToken *string) (*CenterStored, error) {
	rb, err := json.Marshal(center)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/rest/v1/centers/amazon/%s", c.HostURL, centerID), strings.NewReader(string(rb)))

	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, authToken)
	if err != nil {
		return nil, err
	}

	updatedCenter := CenterStored{}
	err = json.Unmarshal(body, &updatedCenter)
	if err != nil {
		return nil, err
	}

	return &updatedCenter, nil
}

// DeleteCenter - Deletes an center
func (c *Client) DeleteCenter(centerID string, authToken *string) error {
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/rest/v1/centers/%s", c.HostURL, centerID), nil)
	if err != nil {
		return err
	}

	body, err := c.doRequest(req, authToken)
	if err != nil {
		return err
	}

	if string(body) != "" {
		return errors.New(string(body))
	}

	return nil
}
