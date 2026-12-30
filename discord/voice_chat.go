package discord

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"thirdeyego/bedrock/utils"

	"github.com/bwmarrin/discordgo"
)

// tell sends a message to an individual Minecraft player.
func (client *Client) tell(player, message string) {
	// Validate the Minecraft player name before using it as a command target.
	if !minecraftPlayerName.MatchString(player) {
		fmt.Println("[VoiceChat] Invalid Minecraft player name:", player)
		return
	}

	text, err := json.Marshal(message)
	if err != nil {
		fmt.Println("[VoiceChat] Could not encode message:", err)
		return
	}

	cmd := fmt.Sprintf(
		`/tellraw %s {"rawtext":[{"text":%s}]}`,
		player,
		text,
	)

	utils.RunCMD(client.Conn, cmd)
}

var minecraftPlayerName = regexp.MustCompile(`^[A-Za-z0-9_]{1,16}$`)

// HandleMinecraftChat receives commands from the Bedrock text packet handler.
func (client *Client) HandleMinecraftChat(requester, message string) {
	prefix := client.Config.VoiceChannelCommandPrefix

	if prefix == "" || !strings.HasPrefix(message, prefix) {
		return
	}

	parts := strings.Fields(message)
	if len(parts) == 0 {
		return
	}

	command := strings.TrimPrefix(parts[0], prefix)
	args := parts[1:]

	var err error

	switch command {
	case "createVoiceChannel":
		err = client.createVoiceChannelCommand(requester, args)

	case "invite":
		err = client.inviteToVoiceChannel(requester, args)

	case "proxvc":
		err = client.createProximityVC(requester, args)

	default:
		return
	}

	if err != nil {
		fmt.Println("[VoiceChat]", err)
		client.tell(requester, "§8[§9VC Error§8] §6"+err.Error())
	}
}

// fetchMember finds a Discord member by username or nickname.
func (client *Client) fetchMember(username string) (*discordgo.Member, error) {
	members, err := client.Session.GuildMembersSearch(
		client.Config.Guild,
		username,
		10,
	)
	if err != nil {
		return nil, err
	}

	for _, member := range members {
		if member.User != nil &&
			(strings.EqualFold(member.User.Username, username) ||
				strings.EqualFold(member.Nick, username)) {
			return member, nil
		}
	}

	return nil, fmt.Errorf("member %s not found", username)
}

// isInPrivateVC checks whether a member is already in a private voice channel.
func (client *Client) isInPrivateVC(member *discordgo.Member) bool {
	state, err := client.Session.State.VoiceState(
		client.Config.Guild,
		member.User.ID,
	)

	if err != nil || state == nil || state.ChannelID == "" {
		return false
	}

	channel, err := client.Session.Channel(state.ChannelID)
	if err != nil {
		return false
	}

	return strings.HasPrefix(channel.Name, "v")
}

// getVoiceCategory finds the configured voice channel category.
func (client *Client) getVoiceCategory() (*discordgo.Channel, error) {
	channels, err := client.Session.GuildChannels(client.Config.Guild)
	if err != nil {
		return nil, err
	}

	for _, channel := range channels {
		if channel.Type == discordgo.ChannelTypeGuildCategory &&
			channel.Name == client.Config.VoiceChannelsCategory {
			return channel, nil
		}
	}

	return nil, fmt.Errorf(
		"voice category %q not found",
		client.Config.VoiceChannelsCategory,
	)
}

// createVoiceChannel creates a restricted Discord voice channel.
func (client *Client) createVoiceChannel(
	name string,
	members []*discordgo.Member,
) (*discordgo.Channel, error) {
	category, err := client.getVoiceCategory()
	if err != nil {
		return nil, err
	}

	overwrites := []*discordgo.PermissionOverwrite{
		{
			ID:   client.Config.VoiceAdminRoleID,
			Type: discordgo.PermissionOverwriteTypeRole,
			Allow: discordgo.PermissionViewChannel |
				discordgo.PermissionVoiceConnect,
		},
		{
			ID:   client.Config.Guild,
			Type: discordgo.PermissionOverwriteTypeRole,
			Deny: discordgo.PermissionViewChannel |
				discordgo.PermissionVoiceConnect,
		},
	}

	for _, member := range members {
		overwrites = append(overwrites,
			&discordgo.PermissionOverwrite{
				ID:   member.User.ID,
				Type: discordgo.PermissionOverwriteTypeMember,
				Allow: discordgo.PermissionViewChannel |
					discordgo.PermissionVoiceConnect |
					discordgo.PermissionVoiceSpeak |
					discordgo.PermissionVoiceUseVAD,
			},
		)
	}

	return client.Session.GuildChannelCreateComplex(
		client.Config.Guild,
		discordgo.GuildChannelCreateData{
			Name:                 name,
			Type:                 discordgo.ChannelTypeGuildVoice,
			ParentID:             category.ID,
			PermissionOverwrites: overwrites,
		},
	)
}

// moveMember moves a Discord member into a voice channel and unmutes/undeafens them.
func (client *Client) moveMember(
	member *discordgo.Member,
	channelID string,
) error {
	if err := client.Session.GuildMemberMove(
		client.Config.Guild,
		member.User.ID,
		&channelID,
	); err != nil {
		return err
	}

	if err := client.Session.GuildMemberMute(
		client.Config.Guild,
		member.User.ID,
		false,
	); err != nil {
		return err
	}

	return client.Session.GuildMemberDeafen(
		client.Config.Guild,
		member.User.ID,
		false,
	)
}

// createVoiceChannelCommand handles !createVoiceChannel.
func (client *Client) createVoiceChannelCommand(
	requester string,
	args []string,
) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: !createVoiceChannel <name> <members...>")
	}

	channelName := "v" + args[0]

	var members []*discordgo.Member

	for _, name := range args[1:] {
		member, err := client.fetchMember(name)
		if err != nil {
			return err
		}

		if client.isInPrivateVC(member) {
			return fmt.Errorf("%s is already in a private VC", name)
		}

		members = append(members, member)
	}

	channel, err := client.createVoiceChannel(channelName, members)
	if err != nil {
		return err
	}

	for _, member := range members {
		if err := client.moveMember(member, channel.ID); err != nil {
			return fmt.Errorf("could not move %s: %w", member.User.Username, err)
		}
	}

	client.tell(
		requester,
		"§8[§9VC§8] §2Created voice channel "+channelName,
	)

	return nil
}

// inviteToVoiceChannel handles !invite.
func (client *Client) inviteToVoiceChannel(
	requester string,
	args []string,
) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: !invite <channel> <username>")
	}

	channelName := "v" + args[0]

	requesterMember, err := client.fetchMember(requester)
	if err != nil {
		return err
	}

	state, err := client.Session.State.VoiceState(
		client.Config.Guild,
		requesterMember.User.ID,
	)
	if err != nil || state == nil || state.ChannelID == "" {
		return fmt.Errorf("you are not in voice chat")
	}

	channel, err := client.Session.Channel(state.ChannelID)
	if err != nil {
		return err
	}

	if channel.Name != channelName {
		return fmt.Errorf("you are not in %s", channelName)
	}

	invitee, err := client.fetchMember(args[1])
	if err != nil {
		return err
	}

	err = client.Session.ChannelPermissionSet(
		channel.ID,
		invitee.User.ID,
		discordgo.PermissionOverwriteTypeMember,
		discordgo.PermissionViewChannel|
			discordgo.PermissionVoiceConnect|
			discordgo.PermissionVoiceSpeak|
			discordgo.PermissionVoiceUseVAD,
		0,
	)
	if err != nil {
		return err
	}

	if err := client.moveMember(invitee, channel.ID); err != nil {
		return err
	}

	client.tell(
		args[1],
		"§8[§9VC§8] §2You joined "+channelName,
	)

	client.tell(
		requester,
		"§8[§9VC§8] §2"+args[1]+" joined",
	)

	return nil
}

// createProximityVC handles !proxvc.
func (client *Client) createProximityVC(
	requester string,
	args []string,
) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: !proxvc <name> <members...>")
	}

	channelName := "p" + args[0]

	var members []*discordgo.Member

	for _, name := range args[1:] {
		member, err := client.fetchMember(name)
		if err != nil {
			continue
		}

		members = append(members, member)
	}

	if len(members) == 0 {
		return fmt.Errorf("no Discord members found")
	}

	channel, err := client.createVoiceChannel(channelName, members)
	if err != nil {
		return err
	}

	moved := 0

	for _, member := range members {
		state, err := client.Session.State.VoiceState(
			client.Config.Guild,
			member.User.ID,
		)

		if err != nil || state == nil || state.ChannelID == "" {
			continue
		}

		if client.isInPrivateVC(member) {
			fmt.Println(
				"[Proximity]",
				member.User.Username,
				"is already in a private VC; skipping",
			)
			continue
		}

		if err := client.moveMember(member, channel.ID); err != nil {
			fmt.Println("[Proximity]", err)
			continue
		}

		moved++
	}

	client.tell(
		requester,
		fmt.Sprintf(
			"§8[§9VC§8] §2Created proximity channel %s (%d members moved)",
			channelName,
			moved,
		),
	)

	return nil
}

// handleVoiceStateUpdate runs whenever a member joins, leaves or moves voice channels.
func (client *Client) handleVoiceStateUpdate(
	s *discordgo.Session,
	v *discordgo.VoiceStateUpdate,
) {
	if v.GuildID != client.Config.Guild {
		return
	}

	// Only check the channel the member left.
	if v.BeforeUpdate == nil || v.BeforeUpdate.ChannelID == "" {
		return
	}

	client.deleteChannelIfEmpty(s, v.BeforeUpdate.ChannelID)
}

// deleteChannelIfEmpty deletes a temporary voice channel if nobody remains.
func (client *Client) deleteChannelIfEmpty(
	s *discordgo.Session,
	channelID string,
) {
	channel, err := s.Channel(channelID)
	if err != nil {
		return
	}

	// Only delete temporary private voice channels.
	if channel.Type != discordgo.ChannelTypeGuildVoice ||
		!strings.HasPrefix(channel.Name, "v") {
		return
	}

	// Get the guild's current cached voice states.
	guild, err := s.State.Guild(client.Config.Guild)
	if err != nil {
		fmt.Println("[VoiceChat] Failed to get guild state:", err)
		return
	}

	// Check whether anyone remains in the channel.
	for _, state := range guild.VoiceStates {
		if state.ChannelID == channelID {
			return
		}
	}

	// Delete the empty channel.
	_, err = s.ChannelDelete(channelID)
	if err != nil {
		fmt.Printf("[VoiceChat] Failed to delete channel %s: %v\n",
			channel.Name, err)
		return
	}

	fmt.Println("[VoiceChat] Deleted empty voice channel:", channel.Name)
}
