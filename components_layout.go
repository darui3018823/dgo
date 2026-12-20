package dgo

import "encoding/json"

// Collapsible is a message layout component that groups components into one
// or more items that users can expand or collapse. Expanding an item happens
// only on the user's client and does not send an interaction.
//
// Collapsibles can be placed at the top level of a message or inside a
// Container, but not inside another Collapsible. They require the
// MessageFlagsIsComponentsV2 message flag.
type Collapsible struct {
	// Unique identifier for the component; auto populated through increment if not provided.
	ID int `json:"id,omitempty"`
	// Items is 1 to 10 collapsible items.
	Items []CollapsibleItem `json:"items"`
}

// CollapsibleItem is one expandable entry of a Collapsible.
type CollapsibleItem struct {
	// Label is plain text displayed for the item; 1-100 characters.
	Label string `json:"label"`
	// Description is plain text displayed below the label; 1-100 characters.
	Description string `json:"description,omitempty"`
	// Expanded reports whether the item is expanded when the message is first displayed.
	Expanded bool `json:"expanded,omitempty"`
	// Components shown when the item is expanded; at least 1. Can contain
	// ActionsRow, Section, TextDisplay, MediaGallery, FileComponent and Separator.
	Components []MessageComponent `json:"components"`
}

// NewCollapsible creates a Collapsible with the given items.
func NewCollapsible(items ...CollapsibleItem) *Collapsible {
	return &Collapsible{Items: items}
}

// Type returns the component type.
func (Collapsible) Type() ComponentType {
	return CollapsibleComponent
}

// MarshalJSON is a method for marshaling Collapsible to a JSON object.
func (c Collapsible) MarshalJSON() ([]byte, error) {
	type collapsible Collapsible
	return Marshal(struct {
		collapsible
		Type ComponentType `json:"type"`
	}{
		collapsible: collapsible(c),
		Type:        c.Type(),
	})
}

// UnmarshalJSON decodes the nested components of each collapsible item.
func (i *CollapsibleItem) UnmarshalJSON(data []byte) error {
	type collapsibleItem CollapsibleItem
	var v struct {
		collapsibleItem
		RawComponents []unmarshalableMessageComponent `json:"components"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*i = CollapsibleItem(v.collapsibleItem)
	i.Components = make([]MessageComponent, len(v.RawComponents))
	for idx, raw := range v.RawComponents {
		i.Components[idx] = raw.MessageComponent
	}
	return nil
}

// OverflowMenu is a message component that displays as a button and opens a
// menu of MenuActionItem entries when clicked.
//
// Overflow menus must be placed inside an ActionsRow (with Buttons and other
// OverflowMenus, but not select menus) or as a Section accessory. They require
// the MessageFlagsIsComponentsV2 message flag.
type OverflowMenu struct {
	// Unique identifier for the component; auto populated through increment if not provided.
	ID int `json:"id,omitempty"`
	// Groups is 1 to 8 groups, with at most 8 MenuActionItems across all groups.
	Groups []OverflowMenuGroup `json:"groups"`
}

// OverflowMenuGroup is a labelled group of items in an OverflowMenu.
type OverflowMenuGroup struct {
	// Label is optional header text displayed above the group; 1-80 characters.
	Label string `json:"label,omitempty"`
	// Components is 1 to 8 MenuActionItems.
	Components []MenuActionItem `json:"components"`
}

// NewOverflowMenu creates an OverflowMenu with the given groups.
func NewOverflowMenu(groups ...OverflowMenuGroup) *OverflowMenu {
	return &OverflowMenu{Groups: groups}
}

// Type returns the component type.
func (OverflowMenu) Type() ComponentType {
	return OverflowMenuComponent
}

// MarshalJSON is a method for marshaling OverflowMenu to a JSON object.
func (m OverflowMenu) MarshalJSON() ([]byte, error) {
	type overflowMenu OverflowMenu
	return Marshal(struct {
		overflowMenu
		Type ComponentType `json:"type"`
	}{
		overflowMenu: overflowMenu(m),
		Type:         m.Type(),
	})
}

// MenuActionItemStyle defines which fields are valid for a MenuActionItem.
type MenuActionItemStyle uint

// Menu action item styles.
const (
	// MenuActionItemStyleDefault is a standard action. Requires CustomID.
	MenuActionItemStyleDefault MenuActionItemStyle = 1
	// MenuActionItemStyleDanger is an action with irreversible consequences. Requires CustomID.
	MenuActionItemStyleDanger MenuActionItemStyle = 2
	// MenuActionItemStyleLink navigates to a URL and does not send an interaction. Requires URL.
	MenuActionItemStyleLink MenuActionItemStyle = 3
)

// MenuActionItem is a single action inside an OverflowMenu group. Clicking a
// non-link item sends a message component interaction with ComponentType
// MenuActionItemComponent.
type MenuActionItem struct {
	// Unique identifier for the component; auto populated through increment if not provided.
	ID int `json:"id,omitempty"`
	// CustomID is required for non-link items and must be empty for link items; 1-100 characters.
	CustomID string `json:"custom_id,omitempty"`
	// Label is the text that appears on the item; 1-80 characters.
	Label string `json:"label"`
	// Style defaults to MenuActionItemStyleDefault when zero.
	Style MenuActionItemStyle `json:"style,omitempty"`
	// Description is text that appears below the label; 1-100 characters.
	Description string `json:"description,omitempty"`
	// URL is required for link items and must be empty otherwise; max 512 characters.
	URL      string          `json:"url,omitempty"`
	Emoji    *ComponentEmoji `json:"emoji,omitempty"`
	Disabled bool            `json:"disabled,omitempty"`
}

// Type returns the component type.
func (MenuActionItem) Type() ComponentType {
	return MenuActionItemComponent
}

// MarshalJSON is a method for marshaling MenuActionItem to a JSON object.
func (i MenuActionItem) MarshalJSON() ([]byte, error) {
	type menuActionItem MenuActionItem
	return Marshal(struct {
		menuActionItem
		Type ComponentType `json:"type"`
	}{
		menuActionItem: menuActionItem(i),
		Type:           i.Type(),
	})
}

// ColorPicker is an interactive modal component that lets users choose a
// color. It must be placed inside a Label. Colors are RGB integers from
// 0x000000 to 0xFFFFFF; transparency is not supported.
type ColorPicker struct {
	ID       int    `json:"id,omitempty"`
	CustomID string `json:"custom_id,omitempty"`
	// Required defaults to true on Discord's side when nil.
	Required *bool `json:"required,omitempty"`
	// Default is the color pre-selected when the modal opens.
	Default *int `json:"default,omitempty"`
	// Value is the submitted color. It is nil when Required is false and the
	// user selected no color. Only present in modal submit interactions.
	Value *int `json:"value,omitempty"`
}

// NewColorPicker creates a ColorPicker with the given custom ID.
func NewColorPicker(customID string) *ColorPicker {
	return &ColorPicker{CustomID: customID}
}

// Type returns the component type.
func (ColorPicker) Type() ComponentType {
	return ColorPickerComponent
}

// MarshalJSON is a method for marshaling ColorPicker to a JSON object.
func (c ColorPicker) MarshalJSON() ([]byte, error) {
	type colorPicker ColorPicker
	return Marshal(struct {
		colorPicker
		Type ComponentType `json:"type"`
	}{
		colorPicker: colorPicker(c),
		Type:        c.Type(),
	})
}

// MaxColorPickerValue is the largest RGB integer a ColorPicker accepts.
const MaxColorPickerValue = 0xFFFFFF
