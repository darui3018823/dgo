package dgo

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestMessageReactionDetails(t *testing.T) {
	var message Message
	if err := json.Unmarshal([]byte(`{
		"reactions":[{
			"count":3,
			"count_details":{"burst":1,"normal":2},
			"me":true,
			"me_burst":true,
			"emoji":{"id":null,"name":"🔥"},
			"burst_colors":["#FF0000","#00FF00"]
		}]
	}`), &message); err != nil {
		t.Fatal(err)
	}
	if len(message.Reactions) != 1 {
		t.Fatalf("reactions = %d", len(message.Reactions))
	}
	reaction := message.Reactions[0]
	if reaction.CountDetails == nil ||
		reaction.CountDetails.Burst != 1 ||
		reaction.CountDetails.Normal != 2 ||
		!reaction.MeBurst ||
		len(reaction.BurstColors) != 2 {
		t.Fatalf("unexpected reaction: %#v", reaction)
	}
}

func TestGatewayMessageReactionBurstFields(t *testing.T) {
	var reaction MessageReactionAdd
	if err := json.Unmarshal([]byte(`{
		"user_id":"reactor",
		"message_id":"message",
		"message_author_id":"author",
		"channel_id":"channel",
		"emoji":{"name":"🔥"},
		"burst":true,
		"burst_colors":["#FF0000"],
		"type":1
	}`), &reaction); err != nil {
		t.Fatal(err)
	}
	if reaction.MessageReaction == nil ||
		reaction.MessageAuthorID != "author" ||
		!reaction.Burst ||
		reaction.Type != ReactionTypeBurst ||
		len(reaction.BurstColors) != 1 {
		t.Fatalf("unexpected gateway reaction: %#v", reaction.MessageReaction)
	}
}

func TestGatewayMessageReactionRemoveEmojiEvent(t *testing.T) {
	session, err := New("Bot token")
	if err != nil {
		t.Fatal(err)
	}
	event, err := session.onEvent(websocket.TextMessage, []byte(`{
		"op":0,
		"s":90,
		"t":"MESSAGE_REACTION_REMOVE_EMOJI",
		"d":{
			"channel_id":"channel",
			"message_id":"message",
			"guild_id":"guild",
			"emoji":{"id":"emoji","name":"party"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	removed, ok := event.Struct.(*MessageReactionRemoveEmoji)
	if !ok {
		t.Fatalf("event struct = %T, want *MessageReactionRemoveEmoji", event.Struct)
	}
	if removed.ChannelID != "channel" ||
		removed.MessageID != "message" ||
		removed.GuildID != "guild" ||
		removed.Emoji.ID != "emoji" ||
		removed.Emoji.Name != "party" {
		t.Fatalf("unexpected remove emoji event: %#v", removed)
	}
	if handlerForInterface(func(*Session, *MessageReactionRemoveEmoji) {}) == nil {
		t.Fatal("typed MessageReactionRemoveEmoji handler was not generated")
	}
}

func TestCurrentMessageTypes(t *testing.T) {
	tests := map[MessageType]int{
		MessageTypeGuildDiscoveryGracePeriodInitialWarning: 16,
		MessageTypeGuildDiscoveryGracePeriodFinalWarning:   17,
		MessageTypeGuildInviteReminder:                     22,
		MessageTypeAutoModerationAction:                    24,
		MessageTypeRoleSubscriptionPurchase:                25,
		MessageTypeInteractionPremiumUpsell:                26,
		MessageTypeStageStart:                              27,
		MessageTypeStageEnd:                                28,
		MessageTypeStageSpeaker:                            29,
		MessageTypeStageTopic:                              31,
		MessageTypeGuildApplicationPremiumSubscription:     32,
		MessageTypeGuildIncidentAlertModeEnabled:           36,
		MessageTypeGuildIncidentAlertModeDisabled:          37,
		MessageTypeGuildIncidentReportRaid:                 38,
		MessageTypeGuildIncidentReportFalseAlarm:           39,
		MessageTypePurchaseNotification:                    44,
		MessageTypePollResult:                              46,
	}
	for messageType, want := range tests {
		if int(messageType) != want {
			t.Errorf("message type = %d, want %d", messageType, want)
		}
	}
	if MessageFlagsHasSnapshot != 1<<14 {
		t.Fatalf("MessageFlagsHasSnapshot = %#x", MessageFlagsHasSnapshot)
	}
	if EmbedTypePollResult != "poll_result" {
		t.Fatalf("EmbedTypePollResult = %q", EmbedTypePollResult)
	}
}

func TestCurrentMessageFields(t *testing.T) {
	payload := []byte(`{
		"id":"message",
		"channel_id":"channel",
		"type":46,
		"nonce":9007199254740993,
		"application_id":"app",
		"stickers":[{"id":"sticker","name":"Dgo","format_type":1}],
		"position":0,
		"role_subscription_data":{
			"role_subscription_listing_id":"listing",
			"tier_name":"Gold",
			"total_months_subscribed":12,
			"is_renewal":true
		},
		"resolved":{
			"users":{"user":{"id":"user"}},
			"members":{},
			"roles":{},
			"channels":{},
			"messages":{},
			"attachments":{}
		},
		"call":{"participants":["user"],"ended_timestamp":null},
		"shared_client_theme":{
			"colors":["5865F2","7258F2"],
			"gradient_angle":45,
			"base_mix":58,
			"base_theme":4
		},
		"interaction_metadata":{
			"id":"interaction",
			"type":2,
			"user":{"id":"user"},
			"authorizing_integration_owners":{"0":"guild"},
			"target_user":{"id":"target"},
			"target_message_id":"target-message"
		}
	}`)

	var message Message
	if err := json.Unmarshal(payload, &message); err != nil {
		t.Fatal(err)
	}
	if string(message.Nonce) != "9007199254740993" {
		t.Fatalf("nonce lost integer precision: %s", message.Nonce)
	}
	if message.ApplicationID != "app" ||
		len(message.Stickers) != 1 ||
		message.Position == nil ||
		*message.Position != 0 {
		t.Fatalf("unexpected application/sticker/position fields: %#v", message)
	}
	if message.RoleSubscriptionData == nil ||
		message.RoleSubscriptionData.RoleSubscriptionListingID != "listing" ||
		!message.RoleSubscriptionData.IsRenewal {
		t.Fatalf("unexpected role subscription data: %#v", message.RoleSubscriptionData)
	}
	if message.Resolved == nil ||
		message.Resolved.Users["user"] == nil ||
		message.Call == nil ||
		message.Call.EndedTimestamp != nil {
		t.Fatalf("unexpected resolved/call fields: %#v", message)
	}
	if message.SharedClientTheme == nil ||
		message.SharedClientTheme.BaseTheme == nil ||
		*message.SharedClientTheme.BaseTheme != SharedClientThemeBaseMidnight {
		t.Fatalf("unexpected shared client theme: %#v", message.SharedClientTheme)
	}
	if message.InteractionMetadata == nil ||
		message.InteractionMetadata.TargetUser == nil ||
		message.InteractionMetadata.TargetUser.ID != "target" ||
		message.InteractionMetadata.TargetMessageID != "target-message" {
		t.Fatalf("unexpected interaction metadata: %#v", message.InteractionMetadata)
	}

	var nullable Message
	if err := json.Unmarshal([]byte(`{
		"nonce":"client-nonce",
		"shared_client_theme":{
			"colors":["5865F2"],
			"gradient_angle":0,
			"base_mix":0,
			"base_theme":null
		}
	}`), &nullable); err != nil {
		t.Fatal(err)
	}
	if string(nullable.Nonce) != `"client-nonce"` ||
		nullable.SharedClientTheme == nil ||
		nullable.SharedClientTheme.BaseTheme != nil {
		t.Fatalf("nullable/string union fields were not preserved: %#v", nullable)
	}
}

func TestMessageSendCurrentFields(t *testing.T) {
	base := SharedClientThemeBaseDark
	data, err := json.Marshal(MessageSend{
		Nonce:        "client-nonce",
		EnforceNonce: true,
		SharedClientTheme: &SharedClientTheme{
			Colors:        []string{"5865F2"},
			GradientAngle: 90,
			BaseMix:       50,
			BaseTheme:     &base,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, field := range []string{`"nonce":"client-nonce"`, `"enforce_nonce":true`, `"shared_client_theme"`} {
		if !strings.Contains(got, field) {
			t.Fatalf("message send JSON missing %s: %s", field, got)
		}
	}
}

func TestDefaultAllowedMentionsDisableParsing(t *testing.T) {
	s, err := New("Bot token")
	if err != nil {
		t.Fatal(err)
	}
	mentions, err := s.resolveAllowedMentions(nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(&MessageSend{Content: "hello <@1>", AllowedMentions: mentions})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"allowed_mentions":{"parse":[]`) {
		t.Fatalf("message JSON does not disable mention parsing: %s", data)
	}

	mentions.Parse = append(mentions.Parse, AllowedMentionTypeEveryone)
	if len(s.AllowedMentions.Parse) != 0 {
		t.Fatal("resolved allowed mentions mutated the session default")
	}
}

func TestValidateAllowedMentions(t *testing.T) {
	oneHundredOne := make([]string, 101)
	tests := map[string]*MessageAllowedMentions{
		"roles parse and IDs": {
			Parse: []AllowedMentionType{AllowedMentionTypeRoles},
			Roles: []string{"1"},
		},
		"users parse and IDs": {
			Parse: []AllowedMentionType{AllowedMentionTypeUsers},
			Users: []string{"1"},
		},
		"too many roles": {
			Roles: oneHundredOne,
		},
		"too many users": {
			Users: oneHundredOne,
		},
		"duplicate parse": {
			Parse: []AllowedMentionType{AllowedMentionTypeEveryone, AllowedMentionTypeEveryone},
		},
		"unknown parse": {
			Parse: []AllowedMentionType{"channels"},
		},
	}
	for name, mentions := range tests {
		t.Run(name, func(t *testing.T) {
			if err := validateAllowedMentions(mentions); err == nil {
				t.Fatal("validateAllowedMentions succeeded")
			}
		})
	}
}

func TestContentWithMoreMentionsReplaced(t *testing.T) {
	s := &Session{StateEnabled: true, State: NewState()}

	user := &User{
		ID:       "user",
		Username: "User Name",
	}

	s.State.GuildAdd(&Guild{ID: "guild"})
	s.State.RoleAdd("guild", &Role{
		ID:          "role",
		Name:        "Role Name",
		Mentionable: true,
	})
	s.State.MemberAdd(&Member{
		User:    user,
		Nick:    "User Nick",
		GuildID: "guild",
	})
	s.State.ChannelAdd(&Channel{
		Name:    "Channel Name",
		GuildID: "guild",
		ID:      "channel",
	})
	m := &Message{
		Content:      "<@&role> <@!user> <@user> <#channel>",
		ChannelID:    "channel",
		MentionRoles: []string{"role"},
		Mentions:     []*User{user},
	}
	if result, _ := m.ContentWithMoreMentionsReplaced(s); result != "@Role Name @User Nick @User Name #Channel Name" {
		t.Error(result)
	}
}
func TestGettingEmojisFromMessage(t *testing.T) {
	msg := "test test <:kitty14:811736565172011058> <:kitty4:811736468812595260>"
	m := &Message{
		Content: msg,
	}
	emojis := m.GetCustomEmojis()
	if len(emojis) < 1 {
		t.Error("No emojis found.")
		return
	}

}

func TestMessage_Reference(t *testing.T) {
	m := &Message{
		ID:        "811736565172011001",
		GuildID:   "811736565172011002",
		ChannelID: "811736565172011003",
	}

	ref := m.Reference()

	if ref.Type != 0 {
		t.Error("Default reference type should be 0")
	}

	if ref.MessageID != m.ID {
		t.Error("Message ID should be the same")
	}

	if ref.GuildID != m.GuildID {
		t.Error("Guild ID should be the same")
	}

	if ref.ChannelID != m.ChannelID {
		t.Error("Channel ID should be the same")
	}
}

func TestMessage_Forward(t *testing.T) {
	m := &Message{
		ID:        "811736565172011001",
		GuildID:   "811736565172011002",
		ChannelID: "811736565172011003",
	}

	ref := m.Forward()

	if ref.Type != MessageReferenceTypeForward {
		t.Error("Reference type should be 1 (forward)")
	}

	if ref.MessageID != m.ID {
		t.Error("Message ID should be the same")
	}

	if ref.GuildID != m.GuildID {
		t.Error("Guild ID should be the same")
	}

	if ref.ChannelID != m.ChannelID {
		t.Error("Channel ID should be the same")
	}
}

func TestMessageReference_DefaultTypeIsDefault(t *testing.T) {
	r := MessageReference{}
	if r.Type != MessageReferenceTypeDefault {
		t.Error("Default message type should be MessageReferenceTypeDefault")
	}
}

func TestMessageDecodesActorAttachmentAndEmbedAdditions(t *testing.T) {
	const payload = `{
		"id":"1","channel_id":"2","type":7,
		"author":{"id":"bot"},
		"actor":{"id":"inviter"},
		"attachments":[{
			"id":"10","filename":"clip.mp4","url":"https://cdn.example/clip.mp4",
			"title":"Clip","description":"alt text","placeholder":"abc","placeholder_version":1,
			"flags":201,
			"clip_participants":[{"id":"streamer"}],
			"clip_created_at":"2026-12-01T10:00:00Z"
		}],
		"embeds":[
			{"type":"audio","url":"https://example.com/a.mp3","flags":64,
			 "audio":{"url":"https://example.com/a.mp3","proxy_url":"https://media.example/a.mp3","content_type":"audio/mpeg"},
			 "image":{"url":"https://example.com/a.gif","content_type":"image/gif","flags":32,"description":"cover"}},
			{"type":"components","components":[{"type":17,"id":1,"components":[{"type":10,"id":2,"content":"Preview"}]}]}
		]
	}`

	var message Message
	if err := json.Unmarshal([]byte(payload), &message); err != nil {
		t.Fatalf("unmarshal message: %v", err)
	}
	if message.Actor == nil || message.Actor.ID != "inviter" {
		t.Fatalf("actor = %#v", message.Actor)
	}

	attachment := message.Attachments[0]
	if attachment.Title != "Clip" || attachment.Description != "alt text" || attachment.Placeholder != "abc" ||
		attachment.PlaceholderVersion != 1 || len(attachment.ClipParticipants) != 1 || attachment.ClipCreatedAt == nil {
		t.Fatalf("unexpected attachment: %#v", attachment)
	}
	wantFlags := MessageAttachmentFlagsIsClip | MessageAttachmentFlagsIsSpoiler |
		MessageAttachmentFlagsContainsGoreContent | MessageAttachmentFlagsContainsSelfHarmContent
	if attachment.Flags != wantFlags || !attachment.Spoiler() {
		t.Fatalf("attachment flags = %b, want %b", attachment.Flags, wantFlags)
	}
	if (*MessageAttachment)(nil).Spoiler() {
		t.Fatal("nil attachment reported as spoiler")
	}

	audio := message.Embeds[0]
	if audio.Type != EmbedTypeAudio || audio.Audio == nil || audio.Audio.ContentType != "audio/mpeg" ||
		audio.Flags != MessageEmbedFlagsContainsGoreContent {
		t.Fatalf("unexpected audio embed: %#v", audio)
	}
	if audio.Image == nil || audio.Image.Flags != MessageEmbedMediaFlagsIsAnimated || audio.Image.Description != "cover" {
		t.Fatalf("unexpected embed image: %#v", audio.Image)
	}

	preview := message.Embeds[1]
	if preview.Type != EmbedTypeComponents || len(preview.Components) != 1 {
		t.Fatalf("unexpected component embed: %#v", preview)
	}
	container, ok := preview.Components[0].(*Container)
	if !ok || len(container.Components) != 1 {
		t.Fatalf("component embed child = %#v", preview.Components[0])
	}
}

func TestMessageEmbedWithoutComponentsMarshalsUnchanged(t *testing.T) {
	got, err := json.Marshal(&MessageEmbed{Title: "Hello", Type: EmbedTypeRich})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"type":"rich","title":"Hello"}` {
		t.Fatalf("embed JSON = %s", got)
	}

	var embed MessageEmbed
	if err := json.Unmarshal([]byte(`{"title":"Hello"}`), &embed); err != nil {
		t.Fatal(err)
	}
	if embed.Components != nil {
		t.Fatalf("components = %#v, want nil", embed.Components)
	}
}

func TestMessageSendAttachmentMetadata(t *testing.T) {
	spoiler := true
	send := &MessageSend{
		Content: "look",
		Files:   []*File{{Name: "a.png", Reader: strings.NewReader("png")}},
		Attachments: []*MessageAttachment{{
			ID: "0", Filename: "a.png", Description: "a cat", IsSpoiler: &spoiler,
		}},
	}
	got, err := json.Marshal(send)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Attachments []map[string]any `json:"attachments"`
	}
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Attachments) != 1 || decoded.Attachments[0]["description"] != "a cat" ||
		decoded.Attachments[0]["is_spoiler"] != true {
		t.Fatalf("attachments JSON = %s", got)
	}

	withoutMetadata, err := json.Marshal(&MessageSend{Content: "plain"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(withoutMetadata), "attachments") {
		t.Fatalf("message without attachment metadata sent attachments: %s", withoutMetadata)
	}
}
