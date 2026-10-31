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
		Description: "Gửi yêu cầu REST API, Webhook hoặc gọi dịch vụ ngoài với retry và xác thực",
		Icon:        "Globe",
		Outputs:     []string{"main"},
		SupportedCredentials: []string{
			"httpBearerAuth",
			"httpHeaderAuth",
			"httpBasicAuth",
		},
		Properties: Properties,
	}
}
