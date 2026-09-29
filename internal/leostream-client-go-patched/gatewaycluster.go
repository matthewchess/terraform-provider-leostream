package leostream

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// GetGatewayClusters - Returns list of gateways clusters
func (c *Client) GetGatewayClusters() ([]GatewayCluster, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/rest/v1/gateway-clusters", c.HostURL), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, nil)
	if err != nil {
		return nil, err
	}

	gatewayclusters := []GatewayCluster{}
	err = json.Unmarshal(body, &gatewayclusters)
	if err != nil {
		return nil, err
	}

	return gatewayclusters, nil
}

// GetGatewayCluster - Returns a specific gatewaycluster
func (c *Client) GetGatewayCluster(gatewayClusterID string) (*GatewayCluster, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/rest/v1/gateway-clusters/%s", c.HostURL, gatewayClusterID), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, nil)
	if err != nil {
		return nil, err
	}

	gatewaycluster := GatewayCluster{}
	err = json.Unmarshal(body, &gatewaycluster)
	if err != nil {
		return nil, err
	}

	return &gatewaycluster, nil
}

// CreateGatewayClusters - Create new gatewaycluster
func (c *Client) CreateGatewayCluster(gatewayCluster GatewayCluster, authToken *string) (*GatewayClustersStored, error) {

	rb, err := json.Marshal(gatewayCluster)
	if err != nil {
		return nil, err
	}

	req1, err1 := http.NewRequest("POST", fmt.Sprintf("%s/rest/v1/gateway-clusters", "http://localhost"), strings.NewReader(string(rb)))

	body1, err1 := c.doRequest(req1, authToken)
	_ = body1
	_ = err1

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/rest/v1/gateway-clusters", c.HostURL), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, authToken)
	if err != nil {
		return nil, err
	}

	gwcluster := GatewayClustersStored{}
	err = json.Unmarshal(body, &gwcluster)
	if err != nil {
		return nil, err
	}

	return &gwcluster, nil
}

// UpdateGatewayCluster - Updates an gatewaycluster
func (c *Client) UpdateGatewayCluster(gatewayClusterID string, gatewayCluster GatewayCluster, authToken *string) (*GatewayClustersStored, error) {
	rb, err := json.Marshal(gatewayCluster)
	if err != nil {
		return nil, err
	}

	req1, err1 := http.NewRequest("PUT", fmt.Sprintf("%s/rest/v1/gateway-clusters/%s", "http://localhost", gatewayClusterID), strings.NewReader(string(rb)))

	body1, err1 := c.doRequest(req1, authToken)
	_ = body1
	_ = err1

	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/rest/v1/gateway-clusters/%s", c.HostURL, gatewayClusterID), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, authToken)
	if err != nil {
		return nil, err
	}

	gwcluster := GatewayClustersStored{}
	err = json.Unmarshal(body, &gwcluster)
	if err != nil {
		return nil, err
	}

	return &gwcluster, nil
}

// DeleteGatewaCluster - Deletes an gatewaycluster
func (c *Client) DeleteGatewayCluster(gatewayClusterID string, authToken *string) error {
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/rest/v1/gateway-clusters/%s", c.HostURL, gatewayClusterID), nil)
	if err != nil {
		return err
	}

	req1, err1 := http.NewRequest("DELETE", fmt.Sprintf("%s/rest/v1/gateway-clusters/%s", "http://localhost", gatewayClusterID), nil)
	body1, err1 := c.doRequest(req1, authToken)
	_ = body1
	_ = err1

	body, err := c.doRequest(req, authToken)
	if err != nil {
		return err
	}

	if string(body) != "" {
		return errors.New(string(body))
	}

	return nil
}
