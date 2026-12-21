// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"thirdeyego/bedrock"
	"thirdeyego/bedrock/utils"
	"thirdeyego/config"
)

func main() {
	utils.Info("=== ThirdEyeGo starting ===")

	cfg, err := config.Load("config.json")
	if err != nil {
		utils.Errorf("Config error: %v", err)
		return
	}

	utils.Success("Configuration loaded successfully!")

	if cfg.Token == "" {
		utils.Error("DISCORD_TOKEN is not set")
		return
	}

	// This runs the bot and automatically reconnects when disconnected.
	bedrock.ReconnectBedrock(cfg)
}
