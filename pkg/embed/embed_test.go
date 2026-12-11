package embed_test

import (
	"testing"

	"github.com/leonelquinteros/gotext"
	"github.com/libtnb/assert/check"
	"github.com/libtnb/assert/must"

	"github.com/acepanel/panel/v3/pkg/embed"
)

func TestViVNLocaleAndAssets(t *testing.T) {
	locale := gotext.NewLocaleFSWithPath("vi_VN", embed.LocalesFS, "locales")
	locale.AddDomain("backend")

	global, description := locale.Get("GLOBAL OPTIONS"), locale.Get("DESCRIPTION")
	must.NotEqual(t, global, "GLOBAL OPTIONS")
	must.NotEqual(t, description, "DESCRIPTION")

	for _, name := range []string{"website/index_vi_VN.html", "website/404_vi_VN.html"} {
		b, err := embed.WebsiteFS.ReadFile(name)
		check.NoError(t, err)
		check.NotEmpty(t, b)
	}

	b, err := embed.ErrorFS.ReadFile("error/418_vi_VN.html")
	check.NoError(t, err)
	check.NotEmpty(t, b)
}
