package dgo

import "testing"

func TestCDNImageURL(t *testing.T) {
	const static = "https://cdn.discordapp.com/avatars/1/HASH.png"
	tests := []struct {
		name       string
		hash       string
		format     ImageFormat
		size       string
		animatable bool
		want       string
	}{
		{"default static", "abc", "", "", true, "https://cdn.discordapp.com/avatars/1/HASH.png"},
		{"default animated", "a_abc", "", "", true, "https://cdn.discordapp.com/avatars/1/HASH.gif"},
		{"unknown format", "abc", "bmp", "", true, "https://cdn.discordapp.com/avatars/1/HASH.png"},
		{"png", "abc", ImageFormatPNG, "64", true, "https://cdn.discordapp.com/avatars/1/HASH.png?size=64"},
		{"jpeg", "abc", ImageFormatJPEG, "", true, "https://cdn.discordapp.com/avatars/1/HASH.jpg"},
		{"webp static", "abc", ImageFormatWebP, "", true, "https://cdn.discordapp.com/avatars/1/HASH.webp"},
		{"avif static", "abc", ImageFormatAVIF, "128", true, "https://cdn.discordapp.com/avatars/1/HASH.avif?size=128"},
		{"webp animated", "a_abc", ImageFormatWebP, "", true, "https://cdn.discordapp.com/avatars/1/HASH.webp?animated=true"},
		{"avif animated", "a_abc", ImageFormatAVIF, "256", true, "https://cdn.discordapp.com/avatars/1/HASH.avif?animated=true&size=256"},
		{"png animated", "a_abc", ImageFormatPNG, "", true, "https://cdn.discordapp.com/avatars/1/HASH.png"},
		{"gif static", "abc", ImageFormatGIF, "", true, "https://cdn.discordapp.com/avatars/1/HASH.png"},
		{"gif animated", "a_abc", ImageFormatGIF, "", true, "https://cdn.discordapp.com/avatars/1/HASH.gif"},
		{"not animatable", "a_abc", ImageFormatAVIF, "", false, "https://cdn.discordapp.com/avatars/1/HASH.avif"},
		{"not animatable gif", "a_abc", ImageFormatGIF, "", false, "https://cdn.discordapp.com/avatars/1/HASH.png"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cdnImageURL(static, tt.hash, tt.format, tt.size, tt.animatable); got != tt.want {
				t.Fatalf("cdnImageURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAvatarDecorationURL(t *testing.T) {
	if got := (*AvatarDecorationData)(nil).URL(ImageFormatPNG, ""); got != "" {
		t.Fatalf("nil decoration URL = %q, want empty", got)
	}
	if got := (&AvatarDecorationData{}).URL(ImageFormatPNG, ""); got != "" {
		t.Fatalf("empty decoration URL = %q, want empty", got)
	}

	d := &AvatarDecorationData{Asset: "a_dec", SKUID: "1"}
	tests := map[ImageFormat]string{
		"":              "https://cdn.discordapp.com/avatar-decoration-presets/a_dec.png",
		ImageFormatPNG:  "https://cdn.discordapp.com/avatar-decoration-presets/a_dec.png",
		ImageFormatJPEG: "https://cdn.discordapp.com/avatar-decoration-presets/a_dec.jpg",
		ImageFormatWebP: "https://cdn.discordapp.com/avatar-decoration-presets/a_dec.webp",
		ImageFormatAVIF: "https://cdn.discordapp.com/avatar-decoration-presets/a_dec.avif",
		ImageFormatGIF:  "https://cdn.discordapp.com/avatar-decoration-presets/a_dec.png",
	}
	for format, want := range tests {
		if got := d.URL(format, ""); got != want {
			t.Fatalf("URL(%q) = %q, want %q", format, got, want)
		}
	}
	if got, want := d.URL(ImageFormatWebP, "96"), "https://cdn.discordapp.com/avatar-decoration-presets/a_dec.webp?size=96"; got != want {
		t.Fatalf("URL with size = %q, want %q", got, want)
	}
}

func TestURLWithFormatMatchesLegacyHelpers(t *testing.T) {
	user := &User{ID: "1", Avatar: "a_av", Banner: "bn", Discriminator: "0"}
	noAvatar := &User{ID: "4194304", Discriminator: "0"}
	member := &Member{GuildID: "2", User: user, Avatar: "mav", Banner: "a_mbn"}
	bareMember := &Member{GuildID: "2", User: user}
	guild := &Guild{ID: "2", Icon: "a_ic", Banner: "gb"}
	preview := &GuildPreview{ID: "2", Icon: "ic"}
	role := &Role{ID: "3", Icon: "ri"}

	pairs := []struct {
		name   string
		legacy string
		format string
	}{
		{"user avatar", user.AvatarURL("64"), user.AvatarURLWithFormat("", "64")},
		{"default avatar", noAvatar.AvatarURL("64"), noAvatar.AvatarURLWithFormat(ImageFormatAVIF, "64")},
		{"user banner", user.BannerURL(""), user.BannerURLWithFormat("", "")},
		{"member avatar", member.AvatarURL("32"), member.AvatarURLWithFormat("", "32")},
		{"member banner", member.BannerURL(""), member.BannerURLWithFormat("", "")},
		{"member avatar fallback", bareMember.AvatarURL(""), bareMember.AvatarURLWithFormat("", "")},
		{"guild icon", guild.IconURL("128"), guild.IconURLWithFormat("", "128")},
		{"guild banner", guild.BannerURL(""), guild.BannerURLWithFormat("", "")},
		{"preview icon", preview.IconURL(""), preview.IconURLWithFormat("", "")},
		{"role icon", role.IconURL("16"), role.IconURLWithFormat("", "16")},
		{"empty guild icon", (&Guild{ID: "2"}).IconURL(""), (&Guild{ID: "2"}).IconURLWithFormat(ImageFormatAVIF, "")},
		{"empty role icon", (&Role{ID: "3"}).IconURL(""), (&Role{ID: "3"}).IconURLWithFormat(ImageFormatAVIF, "")},
	}
	for _, p := range pairs {
		if p.legacy != p.format {
			t.Fatalf("%s: legacy %q != format %q", p.name, p.legacy, p.format)
		}
	}

	formatted := [][2]string{
		{user.AvatarURLWithFormat(ImageFormatAVIF, "64"), "https://cdn.discordapp.com/avatars/1/a_av.avif?animated=true&size=64"},
		{user.BannerURLWithFormat(ImageFormatWebP, ""), "https://cdn.discordapp.com/banners/1/bn.webp"},
		{member.AvatarURLWithFormat(ImageFormatJPEG, ""), "https://cdn.discordapp.com/guilds/2/users/1/avatars/mav.jpg"},
		{member.BannerURLWithFormat(ImageFormatWebP, ""), "https://cdn.discordapp.com/guilds/2/users/1/banners/a_mbn.webp?animated=true"},
		{guild.IconURLWithFormat(ImageFormatAVIF, ""), "https://cdn.discordapp.com/icons/2/a_ic.avif?animated=true"},
		{guild.BannerURLWithFormat(ImageFormatAVIF, ""), "https://cdn.discordapp.com/banners/2/gb.avif"},
		{preview.IconURLWithFormat(ImageFormatGIF, ""), "https://cdn.discordapp.com/icons/2/ic.png"},
		{role.IconURLWithFormat(ImageFormatAVIF, "32"), "https://cdn.discordapp.com/role-icons/3/ri.avif?size=32"},
		{noAvatar.AvatarURLWithFormat(ImageFormatWebP, ""), "https://cdn.discordapp.com/embed/avatars/1.png"},
	}
	for _, f := range formatted {
		if got, want := f[0], f[1]; got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}
