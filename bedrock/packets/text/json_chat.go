package text

import (
	"encoding/json"
	"fmt"
	"strings"

	"thirdeyego/bedrock/utils"
	"thirdeyego/discord"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// ignoredPrefixes contains Minecraft messages that should not be forwarded
// to Discord because they are system/server messages.
var ignoredPrefixes = []string{
	"§2[§7Available Commands§2]§r",
	"§2[§7Paradox§2]§o§7",
	"?link:",
}

// RawTextMessage represents the JSON structure used by Minecraft's rawtext
// messages.
type RawTextMessage struct {
	RawText []struct {
		Text      string `json:"text"`
		Translate string `json:"translate"`
	} `json:"rawtext"`
}

// handleVoiceCommandFromObject extracts the Minecraft player and command
// from rank-formatted anti-cheat chat messages.
func (h *Handler) handleVoiceCommandFromObject(message string) bool {
	nameStart := strings.Index(message, "§7")
	if nameStart == -1 {
		return false
	}

	message = message[nameStart+len("§7"):]

	nameEnd := strings.Index(message, "§r")
	if nameEnd == -1 {
		return false
	}

	requester := strings.TrimSpace(message[:nameEnd])
	requester = strings.TrimSuffix(requester, ":")

	// Extract the command after the formatting reset.
	command := strings.TrimSpace(message[nameEnd+len("§r"):])

	if requester == "" || command == "" {
		return false
	}

	if !strings.HasPrefix(command, h.cfg.VoiceChannelCommandPrefix) {
		return false
	}

	h.discord.HandleMinecraftChat(requester, command)
	return true
}

// handleObject handles Minecraft TextTypeObject packets.
func (h *Handler) handleObject(p *packet.Text) {
	var obj RawTextMessage

	if err := json.Unmarshal([]byte(p.Message), &obj); err != nil {
		fmt.Println("Failed to parse JSON chat:", err)
		return
	}

	var text strings.Builder

	// Combine all text entries from the rawtext array.
	for _, part := range obj.RawText {
		// Ignore messages that use translation keys.
		if part.Translate != "" {
			return
		}

		text.WriteString(part.Text)
	}

	// Get the complete raw message.
	message := text.String()

	// Ignore empty messages.
	if message == "" {
		return
	}

	// Process voice commands before forwarding messages to Discord.
	if h.handleVoiceCommandFromObject(message) {
		return
	}

	// Ignore known Minecraft/server system messages.
	for _, prefix := range ignoredPrefixes {
		if strings.HasPrefix(message, prefix) {
			return
		}
	}

	// Apply Minecraft formatting corrections.
	message = utils.AutoCorrect(message)

	fmt.Println("[In Game]", message)

	if h.cfg.UseEmbed {
		embed := discord.CreateEmbed(discord.EmbedOptions{
			Title:       h.cfg.SetTitle,
			Description: "[In Game] " + message,
			Color:       h.cfg.SetColor,
		})

		if err := h.discord.SendEmbed(h.cfg.Channel, embed); err != nil {
			fmt.Println("Failed to send Discord embed:", err)
		}

		return
	}

	// Forward the message to the configured Discord channel.
	if err := h.discord.SendMessage(h.cfg.Channel, "[In Game] "+message); err != nil {
		fmt.Println("Failed to send Discord message:", err)
	}
}
