package cfutils

import (
	"net/http"

	cfsdk "github.com/codefresh-io/go-sdk/pkg/codefresh"
	"github.com/go-resty/resty/v2"
	"github.com/samber/lo"
)

const Host = "https://g.codefresh.io"

type Client struct {
	cfsdk.Codefresh
	host  string
	token string
}

func New(host, token string) *Client {
	host = lo.CoalesceOrEmpty(host, Host)
	cf := cfsdk.New(&cfsdk.ClientOptions{
		Host:   host,
		Token:  token,
		Client: injectTokenHTTPClient(token),
	})
	return &Client{Codefresh: cf, host: host, token: token}
}

func (c *Client) request() *resty.Request {
	return resty.New().
		SetBaseURL(c.host).
		R().
		SetHeader(_HeaderAccessToken, c.token)
}

func injectTokenHTTPClient(token string) *http.Client {
	return &http.Client{
		Transport: newAccessTokenTransport(token, nil),
	}
}
