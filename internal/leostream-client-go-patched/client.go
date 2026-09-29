package leostream

import (
	"crypto/tls"
	"fmt"
	"golang.org/x/net/publicsuffix"
	"io/ioutil"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strconv"
	"time"
)

// Client struct
type Client struct {
	HostURL    string
	HTTPClient *http.Client
	Token      string
	Auth       AuthStruct
	CookieJar  http.CookieJar
}

// AuthStruct struct
type AuthStruct struct {
	Username string `json:"user_login"`
	Password string `json:"password"`
}

// AuthResponse struct
type AuthResponse struct {
	UserID   int64  `json:"user_id`
	Username string `json:"username`
	Token    string `json:"sid"`
}

// NewClient - Create new Leostream client
func NewClient(host, username, password *string) (*Client, error) {

	// Get the SSL verification variable from the environment
	ssl_verify_env_var := os.Getenv("LEOSTREAM_API_SSL_INSECURE")
	// Parse the ssl flag to a boolean
	ssl_verify, _ := strconv.ParseBool(ssl_verify_env_var)

	// Create cookiejar options
	options := &cookiejar.Options{
		PublicSuffixList: publicsuffix.List, // Use the default public suffix list
	}

	// Initialize a cookie jar
	jar, err := cookiejar.New(options)
	if err != nil {
		return nil, err
	}

	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment, TLSClientConfig: &tls.Config{InsecureSkipVerify: ssl_verify},
	}

	c := Client{
		HTTPClient: &http.Client{Timeout: 10 * time.Second, Transport: tr},
		CookieJar:  jar,
	}

	if host != nil {
		c.HostURL = *host
	}

	// If username or password not provided, return empty client
	if username == nil || password == nil {
		return &c, nil
	}

	c.Auth = AuthStruct{
		Username: *username,
		Password: *password,
	}

	ar, err := c.SignIn()
	if err != nil {
		return nil, err
	}

	c.Token = ar.Token

	return &c, nil
}

// perform a http request with an auth token
func (c *Client) doRequest(req *http.Request, authToken *string) ([]byte, error) {
	token := c.Token

	if authToken != nil {
		token = *authToken
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	// Set cookie on request
	// TODO - refactor to make cookiejar automatically set cookies on request
	u, _ := req.URL.Parse(c.HostURL)
	for _, cookie := range c.CookieJar.Cookies(u) {
		req.AddCookie(cookie)
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	// Update the cookie jar with the cookies from the response
	// TODO - refactor to make cookiejar automatically set cookies on request
	for _, cookie := range res.Cookies() {
		//Add the cookie to the cookie jar
		c.CookieJar.SetCookies(u, []*http.Cookie{cookie})
	}

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	// If status code is not (200 or 201), return error
	statusOK := res.StatusCode >= 200 && res.StatusCode < 300
	if !statusOK {
		return nil, fmt.Errorf("status: %d, body: %s", res.StatusCode, body)
	}

	return body, err
}
