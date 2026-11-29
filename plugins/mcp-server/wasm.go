package main

import (
	"tgp/core"
)

func init() {

	core.InitPlugin(&McpServerPlugin{})
}

func main() {

	// Инициализация не требуется для wasip1
}
