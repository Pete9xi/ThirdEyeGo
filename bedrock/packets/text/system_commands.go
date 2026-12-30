package text

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"

	"thirdeyego/discord"
)

var excludedSystemPackets = []string{
	"commands.tp.successVictim",
	"gameMode.changed",
	"commands.give.successRecipient",
}

type SystemRawText struct {
	Text      string `json:"text"`
	Translate string `json:"translate"`
	With      struct {
		RawText []SystemRawText `json:"rawtext"`
	} `json:"with"`
}

type SystemRawTextMessage struct {
	RawText []SystemRawText `json:"rawtext"`
}

// handleSystemCommand checks JSON text packets for server command feedback.
func (h *Handler) handleSystemCommand(p *packet.Text) {
	var obj SystemRawTextMessage

	if err := json.Unmarshal([]byte(p.Message), &obj); err != nil {
		return
	}

	for _, excluded := range excludedSystemPackets {
		if strings.Contains(p.Message, excluded) {
			return
		}
	}

	raw := obj.RawText
	if len(raw) <= 3 {
		return
	}

	playerName := "Server"
	if raw[1].Translate != "" {
		playerName = raw[1].Translate
	}

	successMessage := raw[3].Translate

	var results []string
	for _, item := range raw[3].With.RawText {
		if item.Text != "" {
			results = append(results, item.Text)
		}
	}

	systemMessage := strings.Join(results, " ")

	switch successMessage {
	case "commands.time.clock.set":
		successMessage = "Set time to"
		if len(results) >= 2 {
			systemMessage = results[1]
		}

	case "commands.gamemode.success.self":
		successMessage = "Set their gamemode"
		if len(results) > 0 {
			systemMessage = getGamemodeText(results[0])
		}

	case "commands.gamemode.success.other":
		successMessage = "Has Set "
		if len(results) > 1 {
			successMessage += results[1] + " gamemode"
		}
		if len(results) > 0 {
			systemMessage = getGamemodeText(results[0])
		}

	case "commands.weather.clear":
		successMessage = "Set the weather to"
		systemMessage = "Clear"

	case "commands.weather.rain":
		successMessage = "Set the weather to"
		systemMessage = "Rain"

	case "commands.weather.thunder":
		successMessage = "Set the weather to"
		systemMessage = "Thunder"

	case "commands.difficulty.success":
		successMessage = "Set the world's difficulty to"
		systemMessage = getDifficultyText(systemMessage)

	case "commands.setworldspawn.success":
		successMessage = "Set world spawn to:"
		if len(results) >= 3 {
			systemMessage = fmt.Sprintf(
				"X: %s Y: %s Z: %s",
				results[0], results[1], results[2],
			)
		}

	case "commands.tp.success":
		successMessage = "Has teleported:"
		if len(results) >= 2 {
			systemMessage = results[0] + " to: " + results[1]
		}

	case "commands.give.success":
		successMessage = "Has given:"
		if len(results) >= 3 {
			systemMessage = fmt.Sprintf(
				"%s item: %s, amount: %s",
				results[2], results[0], results[1],
			)
		}

	case "commands.enchant.success":
		successMessage = "Has enchanted an item for:"
		if len(results) > 0 {
			systemMessage = results[0]
		}

	case "commands.clear.success":
		if len(results) >= 2 {
			successMessage = fmt.Sprintf(
				"Has cleared: %s inventory removing a total of:",
				results[0],
			)
			systemMessage = results[1] + " items"
		}

	case "commands.effect.success":
		if len(results) >= 4 {
			successMessage = "Has given an effect to " + results[2]
			systemMessage = fmt.Sprintf(
				"effect type: %s duration: %s multiplier: %s",
				getPotionResult(results[0]),
				results[3],
				results[1],
			)
		}

	case "commands.message.display.outgoing":
		if !h.cfg.SendWhisperMessages {
			return
		}
		if len(results) >= 2 {
			successMessage = "Has sent a whisper to: " + results[0]
			systemMessage = "Message: " + results[1]
		}

	default:
		return
	}

	message := fmt.Sprintf(
		"[System Message] %s: %s %s",
		playerName,
		successMessage,
		systemMessage,
	)

	if h.cfg.UseEmbed {
		embed := discord.CreateEmbed(discord.EmbedOptions{
			Title:       h.cfg.SetTitle,
			Description: message,
			Color:       h.cfg.SetColor,
		})

		if err := h.discord.SendEmbed(h.cfg.SystemCommandsChannel, embed); err != nil {
			fmt.Println("[SystemCommands] Failed to send Discord embed:", err)
		}
		return
	}

	if err := h.discord.SendMessage(h.cfg.SystemCommandsChannel, message); err != nil {
		fmt.Println("[SystemCommands] Failed to send Discord message:", err)
	}
}

func getGamemodeText(gamemode string) string {
	switch gamemode {
	case "%createWorldScreen.gameMode.creative":
		return "to Creative"
	case "%createWorldScreen.gameMode.survival":
		return "to Survival"
	case "%createWorldScreen.gameMode.adventure":
		return "to Adventure"
	case "%createWorldScreen.gameMode.spectator":
		return "to Spectator"
	default:
		return ""
	}
}

func getDifficultyText(difficulty string) string {
	switch difficulty {
	case "PEACEFUL":
		return "Peaceful"
	case "EASY":
		return "Easy"
	case "NORMAL":
		return "Normal"
	case "HARD":
		return "Hard"
	default:
		return ""
	}
}

func getPotionResult(result string) string {
	result = strings.ReplaceAll(result, "%potion", "")
	return strings.ReplaceAll(result, ".", "")
}
