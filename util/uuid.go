package util

import (
	"github.com/bwmarrin/snowflake"
)

// create snowflake id
func CreateUUID() string {
	node, err := snowflake.NewNode(1) // Assuming '1' as the node ID for demonstration
	if err != nil {
		return ""
	}
	return node.Generate().String()
}
