package packets

import (
	"fmt"
	"thirdeyego/bedrock/packets/text"
	"thirdeyego/config"
	"thirdeyego/discord"

	"github.com/jwalton/gchalk"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type Handler struct {
	cfg         config.Config
	textHandler *text.Handler
	discord     *discord.Client
}

func NewHandler(cfg config.Config, discordClient *discord.Client) *Handler {
	return &Handler{
		cfg:         cfg,
		textHandler: text.NewHandler(cfg, discordClient),
		discord:     discordClient,
	}
}

func StartPacketLoop(
	conn *minecraft.Conn,
	cfg config.Config,
	discordClient *discord.Client,
) error {
	fmt.Println(gchalk.Cyan("Starting packet handler..."))

	handler := NewHandler(cfg, discordClient)

	for {
		pk, err := conn.ReadPacket()
		if err != nil {
			fmt.Printf(gchalk.Red("Connection closed: %v\n"), err)
			return fmt.Errorf("bedrock connection closed: %w", err)
		}

		// Detect server disconnect packets.
		if _, ok := pk.(*packet.Disconnect); ok {
			fmt.Println(gchalk.Red("[BEDROCK] Server sent disconnect packet"))
			return fmt.Errorf("server disconnected the client")
		}

		handler.HandlePacket(pk)
	}
}

func (h *Handler) HandlePacket(pk any) {
	h.debugPacket(pk)

	switch p := pk.(type) {

	case *packet.Text:
		h.textHandler.HandleText(p)

	default:
		// Ignore packets we don't care about.
	}
}

// debugPacket logs incoming packets when debug mode is enabled.
func (h *Handler) debugPacket(pk any) {
	if !h.cfg.Debug {
		return
	}

	packetName := fmt.Sprintf("%T", pk)

	if isSpammyPacket(packetName) {
		return
	}

	if p, ok := pk.(*packet.Text); ok {
		fmt.Println(gchalk.WithCyan().Bold("[Packet] Chat Message"))

		fmt.Printf("  %s %d\n",
			gchalk.Cyan("Type:"),
			p.TextType,
		)

		fmt.Printf("  %s %s\n",
			gchalk.Cyan("Source:"),
			p.SourceName,
		)

		fmt.Printf("  %s %s\n",
			gchalk.Cyan("Message:"),
			p.Message,
		)

		fmt.Printf("  %s %v\n",
			gchalk.Cyan("Parameters:"),
			p.Parameters,
		)
	}
}
