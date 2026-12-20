package dgo

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestCollapsibleAndOverflowMenuRoundTrip(t *testing.T) {
	const payload = `{
		"flags": 32768,
		"components": [
			{"type":24,"id":1,"items":[
				{"label":"Patch notes","description":"v1.2","expanded":true,"components":[
					{"type":10,"id":2,"content":"Fixed bugs"},
					{"type":1,"id":3,"components":[
						{"type":2,"id":4,"style":1,"label":"Ok","custom_id":"ok"},
						{"type":25,"id":5,"groups":[
							{"label":"Manage","components":[
								{"type":26,"id":6,"custom_id":"edit","label":"Edit","description":"Change it"},
								{"type":26,"id":7,"custom_id":"delete","label":"Delete","style":2,"disabled":true}
							]},
							{"components":[
								{"type":26,"id":8,"label":"Docs","style":3,"url":"https://example.com","emoji":{"name":"📘"}}
							]}
						]}
					]}
				]}
			]},
			{"type":9,"id":9,"components":[{"type":10,"id":10,"content":"Row"}],
			 "accessory":{"type":25,"id":11,"groups":[{"components":[{"type":26,"id":12,"custom_id":"more","label":"More"}]}]}},
			{"type":9,"id":13,"components":[{"type":10,"id":14,"content":"Thumb"}],
			 "accessory":{"type":11,"id":15,"size":4,"media":{"url":"https://cdn.example/a.png","proxy_url":"https://media.example/a.png","width":64,"height":64,"content_type":"image/png","flags":1,"content_scan_metadata":{"flags":2},"attachment_id":"77"}}}
		]
	}`

	var message Message
	if err := json.Unmarshal([]byte(payload), &message); err != nil {
		t.Fatalf("unmarshal message: %v", err)
	}
	if len(message.Components) != 3 {
		t.Fatalf("components = %d, want 3", len(message.Components))
	}

	collapsible, ok := message.Components[0].(*Collapsible)
	if !ok {
		t.Fatalf("component 0 is %T, want *Collapsible", message.Components[0])
	}
	if len(collapsible.Items) != 1 {
		t.Fatalf("items = %d", len(collapsible.Items))
	}
	item := collapsible.Items[0]
	if item.Label != "Patch notes" || item.Description != "v1.2" || !item.Expanded || len(item.Components) != 2 {
		t.Fatalf("unexpected item: %#v", item)
	}
	row, ok := item.Components[1].(*ActionsRow)
	if !ok || len(row.Components) != 2 {
		t.Fatalf("item component 1 is %#v", item.Components[1])
	}
	menu, ok := row.Components[1].(*OverflowMenu)
	if !ok {
		t.Fatalf("row component 1 is %T, want *OverflowMenu", row.Components[1])
	}
	if len(menu.Groups) != 2 || menu.Groups[0].Label != "Manage" || len(menu.Groups[0].Components) != 2 {
		t.Fatalf("unexpected menu: %#v", menu)
	}
	deleteItem := menu.Groups[0].Components[1]
	if deleteItem.CustomID != "delete" || deleteItem.Style != MenuActionItemStyleDanger || !deleteItem.Disabled {
		t.Fatalf("unexpected delete item: %#v", deleteItem)
	}
	link := menu.Groups[1].Components[0]
	if link.Style != MenuActionItemStyleLink || link.URL != "https://example.com" || link.Emoji == nil || link.Emoji.Name != "📘" {
		t.Fatalf("unexpected link item: %#v", link)
	}

	section := message.Components[1].(*Section)
	if accessory, ok := section.Accessory.(*OverflowMenu); !ok || accessory.Groups[0].Components[0].CustomID != "more" {
		t.Fatalf("section accessory = %#v", section.Accessory)
	}

	thumbnail := message.Components[2].(*Section).Accessory.(*Thumbnail)
	if thumbnail.Size != ThumbnailSizeSmall {
		t.Fatalf("thumbnail size = %d", thumbnail.Size)
	}
	media := thumbnail.Media
	if media.ProxyURL == "" || media.Width == nil || *media.Width != 64 || media.Flags&UnfurledMediaItemFlagIsAnimated == 0 ||
		media.ContentScanMetadata == nil || media.ContentScanMetadata.Flags&ContentScanMetadataFlagIsGoreContent == 0 ||
		media.AttachmentID != "77" {
		t.Fatalf("unexpected media: %#v", media)
	}

	encoded, err := json.Marshal(message.Components)
	if err != nil {
		t.Fatalf("marshal components: %v", err)
	}
	var reencoded []unmarshalableMessageComponent
	if err := json.Unmarshal(encoded, &reencoded); err != nil {
		t.Fatalf("decode re-encoded components: %v", err)
	}
	if reencoded[0].Type() != CollapsibleComponent || reencoded[1].Type() != SectionComponent {
		t.Fatalf("re-encoded types = %d, %d", reencoded[0].Type(), reencoded[1].Type())
	}
}

func TestNewComponentsMarshalType(t *testing.T) {
	tests := map[string]struct {
		component MessageComponent
		want      string
	}{
		"collapsible": {
			component: NewCollapsible(CollapsibleItem{Label: "A", Components: []MessageComponent{TextDisplay{Content: "x"}}}),
			want:      `{"items":[{"label":"A","components":[{"content":"x","type":10}]}],"type":24}`,
		},
		"overflow menu": {
			component: NewOverflowMenu(OverflowMenuGroup{Components: []MenuActionItem{{CustomID: "a", Label: "A"}}}),
			want:      `{"groups":[{"components":[{"custom_id":"a","label":"A","type":26}]}],"type":25}`,
		},
		"color picker": {
			component: &ColorPicker{CustomID: "accent", Default: intPointer(0x5865F2)},
			want:      `{"custom_id":"accent","default":5793266,"type":28}`,
		},
		"thumbnail with size": {
			component: Thumbnail{Media: UnfurledMediaItem{URL: "attachment://a.png"}, Size: ThumbnailSizeMedium},
			want:      `{"media":{"url":"attachment://a.png"},"size":3,"type":11}`,
		},
		"file upload with file types": {
			component: &FileUpload{CustomID: "files", FileTypes: []string{"image", ".pdf"}},
			want:      `{"custom_id":"files","file_types":["image",".pdf"],"type":19}`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := json.Marshal(test.component)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			assertJSONEqual(t, string(got), test.want)
		})
	}
}

func TestColorPickerModalSubmitDecode(t *testing.T) {
	const payload = `{
		"custom_id":"team_setup",
		"components":[
			{"type":18,"id":1,"component":{"type":28,"id":2,"custom_id":"accent_color","value":5793266}},
			{"type":18,"id":3,"component":{"type":28,"id":4,"custom_id":"secondary","value":null}}
		]
	}`

	var data ModalSubmitInteractionData
	if err := json.Unmarshal([]byte(payload), &data); err != nil {
		t.Fatalf("unmarshal modal submit: %v", err)
	}
	accent, ok := data.Components[0].(*Label).Component.(*ColorPicker)
	if !ok || accent.Value == nil || *accent.Value != 0x5865F2 {
		t.Fatalf("accent picker = %#v", data.Components[0].(*Label).Component)
	}
	secondary := data.Components[1].(*Label).Component.(*ColorPicker)
	if secondary.Value != nil {
		t.Fatalf("secondary value = %v, want nil", *secondary.Value)
	}
}

func TestMenuActionItemInteractionDecode(t *testing.T) {
	const payload = `{"component_type":26,"id":3,"custom_id":"edit"}`

	var data MessageComponentInteractionData
	if err := json.Unmarshal([]byte(payload), &data); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if data.ComponentType != MenuActionItemComponent || data.ID != 3 || data.CustomID != "edit" {
		t.Fatalf("unexpected data: %#v", data)
	}
}

func TestValidateModalColorPickerAndFileTypes(t *testing.T) {
	optional := false
	valid := []MessageComponent{
		NewLabel("Accent", &ColorPicker{CustomID: "accent", Default: intPointer(MaxColorPickerValue)}),
		NewLabel("Secondary", &ColorPicker{CustomID: "secondary", Required: &optional}),
		NewLabel("Proof", &FileUpload{CustomID: "proof", FileTypes: []string{"image", ".pdf"}}),
	}
	if err := ValidateModal("team", "Team", valid); err != nil {
		t.Fatalf("valid modal rejected: %v", err)
	}

	tests := map[string][]MessageComponent{
		"default out of range": {NewLabel("Accent", &ColorPicker{CustomID: "accent", Default: intPointer(MaxColorPickerValue + 1)})},
		"negative default":     {NewLabel("Accent", &ColorPicker{CustomID: "accent", Default: intPointer(-1)})},
		"missing custom ID":    {NewLabel("Accent", &ColorPicker{})},
		"typed nil picker":     {NewLabel("Accent", (*ColorPicker)(nil))},
		"too many file types": {NewLabel("Files", &FileUpload{
			CustomID:  "files",
			FileTypes: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"},
		})},
		"color picker outside label": {&ActionsRow{Components: []MessageComponent{&ColorPicker{CustomID: "accent"}}}},
	}
	for name, components := range tests {
		t.Run(name, func(t *testing.T) {
			if err := ValidateModal("team", "Team", components); !errors.Is(err, ErrInvalidModal) {
				t.Fatalf("error = %v, want ErrInvalidModal", err)
			}
		})
	}
}

func intPointer(value int) *int {
	return &value
}
