package dgo

import (
	"net/url"
	"strings"
)

// ImageFormat is a Discord CDN image format. It is used as the file
// extension of a CDN image URL.
type ImageFormat string

// Valid ImageFormat values.
//
// Not every CDN endpoint supports every format. GIF is only served for
// animated images, and the default user avatar is only served as PNG. The
// *URLWithFormat helpers fall back to PNG where a format is not available.
const (
	ImageFormatPNG  ImageFormat = "png"
	ImageFormatJPEG ImageFormat = "jpg"
	ImageFormatWebP ImageFormat = "webp"
	ImageFormatAVIF ImageFormat = "avif"
	ImageFormatGIF  ImageFormat = "gif"
)

// valid reports whether f is one of the ImageFormat constants.
func (f ImageFormat) valid() bool {
	switch f {
	case ImageFormatPNG, ImageFormatJPEG, ImageFormatWebP, ImageFormatAVIF, ImageFormatGIF:
		return true
	}
	return false
}

// cdnImageURL builds a CDN image URL in the requested format.
//
// staticURL is the endpoint's PNG URL. animatable reports whether the
// endpoint serves animated images, in which case a hash starting with "a_"
// is animated. An empty or unknown format picks GIF for animated images and
// PNG otherwise, matching the format-less URL helpers. GIF falls back to PNG
// for images that are not animated. WebP and AVIF request the animated
// variant with animated=true when the image is animated.
func cdnImageURL(staticURL, hash string, format ImageFormat, size string, animatable bool) string {
	animated := animatable && strings.HasPrefix(hash, "a_")
	if !format.valid() {
		format = ImageFormatPNG
		if animated {
			format = ImageFormatGIF
		}
	}
	if format == ImageFormatGIF && !animated {
		format = ImageFormatPNG
	}

	u := strings.TrimSuffix(staticURL, ".png") + "." + string(format)

	query := url.Values{}
	if animated && (format == ImageFormatWebP || format == ImageFormatAVIF) {
		query.Set("animated", "true")
	}
	if size != "" {
		query.Set("size", size)
	}
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	return u
}

// URL returns the image URL of the avatar decoration, or an empty string if
// it has no asset. The avatar decoration endpoint serves PNG, JPEG, WebP and
// AVIF; any other format falls back to PNG.
//
//	format:  The image format. An empty format returns PNG.
//	size:    The size of the image as a power of two between 16 and 4096.
//	         If size is an empty string, no size parameter is added.
func (d *AvatarDecorationData) URL(format ImageFormat, size string) string {
	if d == nil || d.Asset == "" {
		return ""
	}
	return cdnImageURL(EndpointAvatarDecoration(d.Asset), d.Asset, format, size, false)
}

// AvatarURLWithFormat returns a URL to the user's avatar in the given
// format. Animated avatars requested as WebP or AVIF stay animated. Users
// without an avatar get the default avatar, which is only served as PNG.
//
//	format:  The image format. An empty format behaves like AvatarURL.
//	size:    The size of the avatar as a power of two between 16 and 4096.
//	         If size is an empty string, no size parameter is added.
func (u *User) AvatarURLWithFormat(format ImageFormat, size string) string {
	if u.Avatar == "" {
		return avatarURL("", EndpointDefaultUserAvatar(u.DefaultAvatarIndex()), "", "", size)
	}
	return cdnImageURL(EndpointUserAvatar(u.ID, u.Avatar), u.Avatar, format, size, true)
}

// BannerURLWithFormat returns a URL to the user's banner in the given
// format, or an empty string if the user has no banner.
//
//	format:  The image format. An empty format behaves like BannerURL.
//	size:    The size of the banner as a power of two between 16 and 4096.
func (u *User) BannerURLWithFormat(format ImageFormat, size string) string {
	if u.Banner == "" {
		return ""
	}
	return cdnImageURL(EndpointUserBanner(u.ID, u.Banner), u.Banner, format, size, true)
}

// AvatarURLWithFormat returns a URL to the member's guild avatar in the
// given format, falling back to the user's avatar.
//
//	format:  The image format. An empty format behaves like AvatarURL.
//	size:    The size of the avatar as a power of two between 16 and 4096.
func (m *Member) AvatarURLWithFormat(format ImageFormat, size string) string {
	if m.Avatar == "" {
		return m.User.AvatarURLWithFormat(format, size)
	}
	return cdnImageURL(EndpointGuildMemberAvatar(m.GuildID, m.User.ID, m.Avatar), m.Avatar, format, size, true)
}

// BannerURLWithFormat returns a URL to the member's guild banner in the
// given format, falling back to the user's banner.
//
//	format:  The image format. An empty format behaves like BannerURL.
//	size:    The size of the banner as a power of two between 16 and 4096.
func (m *Member) BannerURLWithFormat(format ImageFormat, size string) string {
	if m.Banner == "" {
		return m.User.BannerURLWithFormat(format, size)
	}
	return cdnImageURL(EndpointGuildMemberBanner(m.GuildID, m.User.ID, m.Banner), m.Banner, format, size, true)
}

// IconURLWithFormat returns a URL to the guild's icon in the given format,
// or an empty string if the guild has no icon.
//
//	format:  The image format. An empty format behaves like IconURL.
//	size:    The size of the icon as a power of two between 16 and 4096.
func (g *Guild) IconURLWithFormat(format ImageFormat, size string) string {
	if g.Icon == "" {
		return ""
	}
	return cdnImageURL(EndpointGuildIcon(g.ID, g.Icon), g.Icon, format, size, true)
}

// BannerURLWithFormat returns a URL to the guild's banner in the given
// format, or an empty string if the guild has no banner.
//
//	format:  The image format. An empty format behaves like BannerURL.
//	size:    The size of the banner as a power of two between 16 and 4096.
func (g *Guild) BannerURLWithFormat(format ImageFormat, size string) string {
	if g.Banner == "" {
		return ""
	}
	return cdnImageURL(EndpointGuildBanner(g.ID, g.Banner), g.Banner, format, size, true)
}

// IconURLWithFormat returns a URL to the guild's icon in the given format,
// or an empty string if the guild has no icon.
//
//	format:  The image format. An empty format behaves like IconURL.
//	size:    The size of the icon as a power of two between 16 and 4096.
func (g *GuildPreview) IconURLWithFormat(format ImageFormat, size string) string {
	if g.Icon == "" {
		return ""
	}
	return cdnImageURL(EndpointGuildIcon(g.ID, g.Icon), g.Icon, format, size, true)
}

// IconURLWithFormat returns a URL to the role's icon in the given format, or
// an empty string if the role has no icon. Role icons are not served as GIF;
// GIF falls back to PNG.
//
//	format:  The image format. An empty format behaves like IconURL.
//	size:    The size of the icon as a power of two between 16 and 4096.
func (r *Role) IconURLWithFormat(format ImageFormat, size string) string {
	if r.Icon == "" {
		return ""
	}
	return cdnImageURL(EndpointRoleIcon(r.ID, r.Icon), r.Icon, format, size, false)
}
