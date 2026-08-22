package leostream

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	leostreamclient "gitlab.com/hocmodo/leostream-client-go"
)

// poolAssignmentAPIModel augments the client model until power_on is exposed
// by leostream-client-go.
type poolAssignmentAPIModel struct {
	leostreamclient.PoolAssignment
	Power_on int64 `json:"power_on"`
}

type poolAssignmentsStoredAPIModel struct {
	Stored_data poolAssignmentAPIModel `json:"stored_data,omitempty"`
}

func getPoolAssignment(ctx context.Context, client *leostreamclient.Client, policyID, assignmentID string) (*poolAssignmentAPIModel, error) {
	body, err := doPoolAssignmentRequest(ctx, client, http.MethodGet, fmt.Sprintf("/rest/v1/policies/%s/pool-assignments/%s", policyID, assignmentID), nil)
	if err != nil {
		return nil, err
	}

	var assignment poolAssignmentAPIModel
	if err := json.Unmarshal(body, &assignment); err != nil {
		return nil, err
	}

	return &assignment, nil
}

func createPoolAssignment(ctx context.Context, client *leostreamclient.Client, assignment leostreamclient.PoolAssignment, powerOn int64, policyID string) (*leostreamclient.PoolAssignmentssStored, error) {
	return writePoolAssignment(ctx, client, http.MethodPost, fmt.Sprintf("/rest/v1/policies/%s/pool-assignments", policyID), assignment, powerOn)
}

func updatePoolAssignment(ctx context.Context, client *leostreamclient.Client, assignmentID string, assignment leostreamclient.PoolAssignment, powerOn int64, policyID string) (*leostreamclient.PoolAssignmentssStored, error) {
	return writePoolAssignment(ctx, client, http.MethodPut, fmt.Sprintf("/rest/v1/policies/%s/pool-assignments/%s", policyID, assignmentID), assignment, powerOn)
}

func writePoolAssignment(ctx context.Context, client *leostreamclient.Client, method, requestPath string, assignment leostreamclient.PoolAssignment, powerOn int64) (*leostreamclient.PoolAssignmentssStored, error) {
	payload, err := json.Marshal(poolAssignmentAPIModel{
		PoolAssignment: assignment,
		Power_on:       powerOn,
	})
	if err != nil {
		return nil, err
	}

	body, err := doPoolAssignmentRequest(ctx, client, method, requestPath, strings.NewReader(string(payload)))
	if err != nil {
		return nil, err
	}

	var response poolAssignmentsStoredAPIModel
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &leostreamclient.PoolAssignmentssStored{Stored_data: response.Stored_data.PoolAssignment}, nil
}

func doPoolAssignmentRequest(ctx context.Context, client *leostreamclient.Client, method, requestPath string, requestBody io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, client.HostURL+requestPath, requestBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+client.Token)
	if client.CookieJar != nil {
		for _, cookie := range client.CookieJar.Cookies(req.URL) {
			req.AddCookie(cookie)
		}
	}

	response, err := client.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if client.CookieJar != nil {
		client.CookieJar.SetCookies(req.URL, response.Cookies())
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("status: %d, body: %s", response.StatusCode, body)
	}

	return body, nil
}
