package nodes

import (
	"deskmation/internal/node"

	_ "deskmation/internal/nodes/code"
	_ "deskmation/internal/nodes/compression"
	_ "deskmation/internal/nodes/crypto"
	_ "deskmation/internal/nodes/datetime"
	_ "deskmation/internal/nodes/desktopnotification"
	_ "deskmation/internal/nodes/discord"
	_ "deskmation/internal/nodes/emailsend"
	_ "deskmation/internal/nodes/executecommand"
	_ "deskmation/internal/nodes/filesystem"
	_ "deskmation/internal/nodes/filter"
	_ "deskmation/internal/nodes/htmlextract"
	_ "deskmation/internal/nodes/httprequest"
	_ "deskmation/internal/nodes/ifcondition"
	_ "deskmation/internal/nodes/itemlists"
	_ "deskmation/internal/nodes/localfiletrigger"
	_ "deskmation/internal/nodes/manualtrigger"
	_ "deskmation/internal/nodes/mysql"
	_ "deskmation/internal/nodes/postgres"
	_ "deskmation/internal/nodes/scheduletrigger"
	_ "deskmation/internal/nodes/setfields"
	_ "deskmation/internal/nodes/slack"
	_ "deskmation/internal/nodes/spreadsheet"
	_ "deskmation/internal/nodes/sqlite"
	_ "deskmation/internal/nodes/stopanderror"
	_ "deskmation/internal/nodes/switchnode"
	_ "deskmation/internal/nodes/telegram"
	_ "deskmation/internal/nodes/wait"
	_ "deskmation/internal/nodes/webhooktrigger"
)

// Type aliases để tương thích ngược với các file đã import deskmation/internal/nodes
type NodeDescriptor = node.NodeDescriptor
type NodeHandler = node.NodeHandler
type Registry = node.Registry

// DefaultRegistry trả về registry mặc định đã đăng ký đầy đủ các node
func DefaultRegistry() *node.Registry {
	return node.DefaultRegistry()
}

// Register đăng ký handler
func Register(h node.NodeHandler) {
	node.Register(h)
}
