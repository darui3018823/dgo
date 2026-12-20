package dgo

import (
	"net/http"
	"strings"
	"testing"
)

func TestPermissionsAndInviteTargetEndpointBuilders(t *testing.T) {
	tests := map[string]struct {
		got  string
		want string
	}{
		"guild member permissions": {
			got:  EndpointGuildMemberPermissions("guild", "user"),
			want: EndpointAPI + "guilds/guild/permissions/member/user",
		},
		"guild role permissions": {
			got:  EndpointGuildRolePermissions("guild", "role"),
			want: EndpointAPI + "guilds/guild/permissions/role/role",
		},
		"channel member permissions": {
			got:  EndpointChannelMemberPermissions("channel", "user"),
			want: EndpointAPI + "channels/channel/permissions/member/user",
		},
		"channel role permissions": {
			got:  EndpointChannelRolePermissions("channel", "role"),
			want: EndpointAPI + "channels/channel/permissions/role/role",
		},
		"invite target user": {
			got:  EndpointInviteTargetUser("invite", "user"),
			want: EndpointAPI + "invites/invite/target-users/user",
		},
		"invite target users bulk add": {
			got:  EndpointInviteTargetUsersBulkAdd("invite"),
			want: EndpointAPI + "invites/invite/target-users/bulk-add",
		},
		"invite target users bulk delete": {
			got:  EndpointInviteTargetUsersBulkDelete("invite"),
			want: EndpointAPI + "invites/invite/target-users/bulk-delete",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if test.got != test.want {
				t.Fatalf("endpoint = %q, want %q", test.got, test.want)
			}
		})
	}
}

func TestPermissionsAndInviteTargetRESTEndpoints(t *testing.T) {
	disabled := false
	shard := 2
	maxAge := 0

	tests := []struct {
		name         string
		method       string
		path         string
		query        string
		requestBody  string
		responseCode int
		responseBody string
		call         func(*Session) error
	}{
		{
			name:         "guild member permissions",
			method:       http.MethodGet,
			path:         "/api/v10/guilds/1/permissions/member/2",
			responseCode: http.StatusOK,
			responseBody: `{"permissions":"2251799813685247"}`,
			call: func(session *Session) error {
				permissions, err := session.GuildMemberPermissions("1", "2")
				if err == nil && permissions != 2251799813685247 {
					t.Fatalf("permissions = %d", permissions)
				}
				return err
			},
		},
		{
			name:         "guild role permissions",
			method:       http.MethodGet,
			path:         "/api/v10/guilds/1/permissions/role/3",
			responseCode: http.StatusOK,
			responseBody: `{"permissions":"1024"}`,
			call: func(session *Session) error {
				permissions, err := session.GuildRolePermissions("1", "3")
				if err == nil && permissions != PermissionViewChannel {
					t.Fatalf("permissions = %d", permissions)
				}
				return err
			},
		},
		{
			name:         "channel member permissions default masking",
			method:       http.MethodGet,
			path:         "/api/v10/channels/4/permissions/member/2",
			responseCode: http.StatusOK,
			responseBody: `{"permissions":"3072"}`,
			call: func(session *Session) error {
				permissions, err := session.ChannelMemberPermissions("4", "2", nil)
				if err == nil && permissions != PermissionViewChannel|PermissionSendMessages {
					t.Fatalf("permissions = %d", permissions)
				}
				return err
			},
		},
		{
			name:         "channel role permissions without implicit masking",
			method:       http.MethodGet,
			path:         "/api/v10/channels/4/permissions/role/3",
			query:        "implicit=false",
			responseCode: http.StatusOK,
			responseBody: `{"permissions":"0"}`,
			call: func(session *Session) error {
				_, err := session.ChannelRolePermissions("4", "3", &ChannelPermissionsParams{Implicit: &disabled})
				return err
			},
		},
		{
			name:         "invite target user add",
			method:       http.MethodPut,
			path:         "/api/v10/invites/code/target-users/2",
			responseCode: http.StatusNoContent,
			call: func(session *Session) error {
				return session.InviteTargetUserAdd("code", "2")
			},
		},
		{
			name:         "invite target user remove",
			method:       http.MethodDelete,
			path:         "/api/v10/invites/code/target-users/2",
			responseCode: http.StatusNoContent,
			call: func(session *Session) error {
				return session.InviteTargetUserRemove("code", "2")
			},
		},
		{
			name:         "invite target users bulk add",
			method:       http.MethodPost,
			path:         "/api/v10/invites/code/target-users/bulk-add",
			requestBody:  `{"user_ids":["2","5"]}`,
			responseCode: http.StatusNoContent,
			call: func(session *Session) error {
				return session.InviteTargetUsersBulkAdd("code", []string{"2", "5"})
			},
		},
		{
			name:         "invite target users bulk delete",
			method:       http.MethodPost,
			path:         "/api/v10/invites/code/target-users/bulk-delete",
			requestBody:  `{"user_ids":["2"]}`,
			responseCode: http.StatusNoContent,
			call: func(session *Session) error {
				return session.InviteTargetUsersBulkDelete("code", []string{"2"})
			},
		},
		{
			name:         "create invite with target users and roles",
			method:       http.MethodPost,
			path:         "/api/v10/channels/4/invites",
			requestBody:  `{"max_age":0,"max_uses":1,"unique":true,"target_user_ids":["2","5"],"role_ids":["3"]}`,
			responseCode: http.StatusOK,
			responseBody: `{"code":"abc","max_age":0,"max_uses":1}`,
			call: func(session *Session) error {
				invite, err := session.ChannelInviteCreateComplex("4", &ChannelInviteCreateParams{
					MaxAge:        &maxAge,
					MaxUses:       1,
					Unique:        true,
					TargetUserIDs: []string{"2", "5"},
					RoleIDs:       []string{"3"},
				})
				if err == nil && (invite == nil || invite.Code != "abc") {
					t.Fatalf("invite = %#v", invite)
				}
				return err
			},
		},
		{
			name:         "create invite with no options sends empty object",
			method:       http.MethodPost,
			path:         "/api/v10/channels/4/invites",
			requestBody:  `{}`,
			responseCode: http.StatusOK,
			responseBody: `{"code":"abc"}`,
			call: func(session *Session) error {
				_, err := session.ChannelInviteCreateComplex("4", nil)
				return err
			},
		},
		{
			name:         "user guilds with shard",
			method:       http.MethodGet,
			path:         "/api/v10/users/@me/guilds",
			query:        "limit=200&shard=2&with_counts=true",
			responseCode: http.StatusOK,
			responseBody: `[{"id":"1","name":"guild"}]`,
			call: func(session *Session) error {
				guilds, err := session.UserGuildsComplex(&UserGuildsParams{Limit: 200, WithCounts: true, Shard: &shard})
				if err == nil && len(guilds) != 1 {
					t.Fatalf("guilds = %#v", guilds)
				}
				return err
			},
		},
		{
			name:         "legacy user guilds keeps query",
			method:       http.MethodGet,
			path:         "/api/v10/users/@me/guilds",
			query:        "after=9&limit=10",
			responseCode: http.StatusOK,
			responseBody: `[]`,
			call: func(session *Session) error {
				_, err := session.UserGuilds(10, "", "9", false)
				return err
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			session, err := New("Bot token")
			if err != nil {
				t.Fatal(err)
			}
			requests := 0
			session.Client.Transport = roundTripperFunc(func(request *http.Request) (*http.Response, error) {
				requests++
				if request.Method != test.method {
					t.Fatalf("method = %q, want %q", request.Method, test.method)
				}
				if request.URL.Path != test.path {
					t.Fatalf("path = %q, want %q", request.URL.Path, test.path)
				}
				if request.URL.RawQuery != test.query {
					t.Fatalf("query = %q, want %q", request.URL.RawQuery, test.query)
				}
				body, err := readRequestBody(request)
				if err != nil {
					t.Fatal(err)
				}
				assertJSONEqual(t, body, test.requestBody)
				return jsonResponse(test.responseCode, test.responseBody), nil
			})

			if err := test.call(session); err != nil {
				t.Fatal(err)
			}
			if requests != 1 {
				t.Fatalf("requests = %d, want 1", requests)
			}
		})
	}
}

func TestPermissionsAndInviteTargetValidation(t *testing.T) {
	session := &Session{}
	tooMany := make([]string, MaxInviteTargetUsers+1)
	negative := -1

	tests := map[string]func() error{
		"empty guild": func() error {
			_, err := session.GuildMemberPermissions("", "2")
			return err
		},
		"empty role": func() error {
			_, err := session.GuildRolePermissions("1", " ")
			return err
		},
		"empty channel": func() error {
			_, err := session.ChannelMemberPermissions("", "2", nil)
			return err
		},
		"empty invite": func() error {
			return session.InviteTargetUserAdd("", "2")
		},
		"empty target user": func() error {
			return session.InviteTargetUserRemove("code", "")
		},
		"no bulk users": func() error {
			return session.InviteTargetUsersBulkAdd("code", nil)
		},
		"too many bulk users": func() error {
			return session.InviteTargetUsersBulkDelete("code", tooMany)
		},
		"too many invite target users": func() error {
			_, err := session.ChannelInviteCreateComplex("4", &ChannelInviteCreateParams{TargetUserIDs: tooMany})
			return err
		},
		"negative shard": func() error {
			_, err := session.UserGuildsComplex(&UserGuildsParams{Shard: &negative})
			return err
		},
	}

	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			err := call()
			if err == nil || strings.Contains(err.Error(), "HTTP") {
				t.Fatalf("error = %v, want a validation error", err)
			}
		})
	}
}
