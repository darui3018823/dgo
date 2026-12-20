package dgo

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// permissionsResponse is the body returned by Discord's computed-permissions
// endpoints.
type permissionsResponse struct {
	Permissions int64 `json:"permissions,string"`
}

// ChannelPermissionsParams are optional query parameters for the channel
// computed-permissions endpoints.
type ChannelPermissionsParams struct {
	// Implicit controls implicit permission masking for a missing
	// VIEW_CHANNEL, or a missing CONNECT in voice and stage channels. Discord
	// applies it when nil or true; set it to false to disable masking. It is
	// never applied when the target member is a bot.
	Implicit *bool
}

// GuildMemberPermissions returns the member's computed guild permissions,
// combining their roles with @everyone, as calculated by Discord.
func (s *Session) GuildMemberPermissions(guildID, userID string, options ...RequestOption) (int64, error) {
	if err := requireIDs("guild", guildID, "user", userID); err != nil {
		return 0, err
	}
	return s.requestPermissions(
		EndpointGuildMemberPermissions(guildID, userID),
		EndpointGuildMemberPermissions(guildID, ""),
		options...,
	)
}

// GuildRolePermissions returns the combined guild permissions of the role and
// @everyone. Other roles and member-specific restrictions are not included.
func (s *Session) GuildRolePermissions(guildID, roleID string, options ...RequestOption) (int64, error) {
	if err := requireIDs("guild", guildID, "role", roleID); err != nil {
		return 0, err
	}
	return s.requestPermissions(
		EndpointGuildRolePermissions(guildID, roleID),
		EndpointGuildRolePermissions(guildID, ""),
		options...,
	)
}

// ChannelMemberPermissions returns the member's computed permissions in the
// channel, including their roles and member-specific overwrites, as
// calculated by Discord. Threads use their parent channel's overwrites.
// params may be nil.
func (s *Session) ChannelMemberPermissions(channelID, userID string, params *ChannelPermissionsParams, options ...RequestOption) (int64, error) {
	if err := requireIDs("channel", channelID, "user", userID); err != nil {
		return 0, err
	}
	return s.requestPermissions(
		EndpointChannelMemberPermissions(channelID, userID)+params.query(),
		EndpointChannelMemberPermissions(channelID, ""),
		options...,
	)
}

// ChannelRolePermissions returns the permissions granted in the channel by
// the role together with @everyone, applying their channel overwrites. Other
// roles and member-specific overwrites are not included. params may be nil.
func (s *Session) ChannelRolePermissions(channelID, roleID string, params *ChannelPermissionsParams, options ...RequestOption) (int64, error) {
	if err := requireIDs("channel", channelID, "role", roleID); err != nil {
		return 0, err
	}
	return s.requestPermissions(
		EndpointChannelRolePermissions(channelID, roleID)+params.query(),
		EndpointChannelRolePermissions(channelID, ""),
		options...,
	)
}

func (p *ChannelPermissionsParams) query() string {
	if p == nil || p.Implicit == nil {
		return ""
	}
	v := url.Values{}
	if *p.Implicit {
		v.Set("implicit", "true")
	} else {
		v.Set("implicit", "false")
	}
	return "?" + v.Encode()
}

func (s *Session) requestPermissions(endpoint, bucket string, options ...RequestOption) (int64, error) {
	body, err := s.RequestWithBucketID(http.MethodGet, endpoint, nil, bucket, options...)
	if err != nil {
		return 0, err
	}
	var response permissionsResponse
	if err := unmarshal(body, &response); err != nil {
		return 0, err
	}
	return response.Permissions, nil
}

// requireIDs returns an error naming the first empty ID. Arguments are
// name/value pairs.
func requireIDs(pairs ...string) error {
	for i := 0; i+1 < len(pairs); i += 2 {
		if strings.TrimSpace(pairs[i+1]) == "" {
			return fmt.Errorf("%s ID cannot be empty", pairs[i])
		}
	}
	return nil
}
