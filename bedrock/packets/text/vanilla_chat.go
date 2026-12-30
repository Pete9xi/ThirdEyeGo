package text

import (
	"strings"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func (h *Handler) handleChat(p *packet.Text) {
	if p.SourceName == "" || p.Message == "" {
		return
	}

	message := strings.TrimSpace(p.Message)

	if !strings.HasPrefix(message, h.cfg.VoiceChannelCommandPrefix) {
		return
	}

	h.discord.HandleMinecraftChat(p.SourceName, message)
}
