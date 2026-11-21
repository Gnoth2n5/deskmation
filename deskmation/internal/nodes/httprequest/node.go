package httprequest

import (
	"deskmation/internal/node"
)

func init() {
	node.Register(&HTTPRequestNode{})
}

// HTTPRequestNode triển khai node HTTP Request với hỗ trợ retry và credential injection
type HTTPRequestNode struct{}

func (n *HTTPRequestNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{
		Type:        "deskmation.httpRequest",
		Name:        "HTTP Request",
		Category:    "action",
		Description: "Call an HTTP API with authentication, retries, and pagination",
		Icon:        "Globe",
		Outputs:     []string{"main"},
		SupportedCredentials: []string{
			"httpBearerAuth",
			"httpHeaderAuth",
			"httpBasicAuth",
			"httpOAuth2", "httpOAuth1", "httpDigestAuth",
		},
		Properties: Properties,
	}
}
