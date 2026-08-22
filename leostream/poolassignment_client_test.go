package leostream

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	leostreamclient "gitlab.com/hocmodo/leostream-client-go"
)

func TestPoolAssignmentPowerOnRoundTrip(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected authorization header: %q", r.Header.Get("Authorization"))
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/v1/policies/2/pool-assignments/6":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":6,"policy_id":2,"pool_id":10,"power_on":1,"start_if_stopped":1,"offer_filter_json":{"join":"O"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/rest/v1/policies/2/pool-assignments/6":
			var payload map[string]any
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("decode request: %v", err)
			}
			if payload["power_on"] != float64(1) {
				t.Errorf("expected power_on 1, got %#v", payload["power_on"])
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"stored_data":{"id":6,"power_on":1}}`))
		default:
			http.Error(w, "unexpected request", http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := &leostreamclient.Client{
		HostURL:    server.URL,
		HTTPClient: server.Client(),
		Token:      "test-token",
	}

	assignment, err := getPoolAssignment(context.Background(), client, "2", "6")
	if err != nil {
		t.Fatalf("get pool assignment: %v", err)
	}
	if assignment.Power_on != 1 {
		t.Fatalf("expected power_on 1, got %d", assignment.Power_on)
	}

	stored, err := updatePoolAssignment(context.Background(), client, "6", assignment.PoolAssignment, 1, "2")
	if err != nil {
		t.Fatalf("update pool assignment: %v", err)
	}
	if stored.Stored_data.ID != 6 {
		t.Fatalf("expected assignment ID 6, got %d", stored.Stored_data.ID)
	}
}

func TestPoolAssignmentRequestReturnsAPIError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "invalid power_on", http.StatusBadRequest)
	}))
	defer server.Close()

	client := &leostreamclient.Client{HostURL: server.URL, HTTPClient: server.Client()}
	_, err := getPoolAssignment(context.Background(), client, "2", "6")
	if err == nil {
		t.Fatal("expected API error")
	}
}
