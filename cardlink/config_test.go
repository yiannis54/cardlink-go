package cardlink

import (
	"strings"
	"testing"
)

func TestConfig_VPOSXMLURL(t *testing.T) {
	cfg := Config{Environment: Production, Partner: Cardlink}
	u, err := cfg.VPOSXMLURL()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(u.Path, "/vpos/xmlpayvpos") {
		t.Fatalf("path: %s", u.Path)
	}
}

func TestConfig_RedirectURL(t *testing.T) {
	t.Run("sandbox cardlink", func(t *testing.T) {
		cfg := Config{Environment: Sandbox, Partner: Cardlink}
		u, err := cfg.RedirectURL()
		if err != nil {
			t.Fatal(err)
		}
		if u.String() != "https://ecommerce-test.cardlink.gr/vpos/shophandlermpi" {
			t.Fatalf("got %s", u.String())
		}
	})

	t.Run("production cardlink", func(t *testing.T) {
		cfg := Config{Environment: Production, Partner: Cardlink}
		u, err := cfg.RedirectURL()
		if err != nil {
			t.Fatal(err)
		}
		if u.String() != "https://ecommerce.cardlink.gr/vpos/shophandlermpi" {
			t.Fatalf("got %s", u.String())
		}
	})

	t.Run("redirect base override", func(t *testing.T) {
		cfg := Config{
			Environment:     Production,
			Partner:         Cardlink,
			RedirectBaseURL: "https://cardlink.example/",
		}
		u, err := cfg.RedirectURL()
		if err != nil {
			t.Fatal(err)
		}
		if u.String() != "https://cardlink.example/vpos/shophandlermpi" {
			t.Fatalf("got %s", u.String())
		}
	})
}

func TestConfig_OverrideBase(t *testing.T) {
	t.Run("should return sandbox host", func(t *testing.T) {
		cfg := Config{
			Environment: Sandbox,
			Partner:     Cardlink,
		}
		u, err := cfg.VPOSXMLURL()
		if err != nil {
			t.Fatal(err)
		}
		if u.Scheme != "https" || u.Host != "ecommerce-test.cardlink.gr" {
			t.Fatalf("got %s", u.String())
		}
	})

	t.Run("should return worldline production host", func(t *testing.T) {
		cfg := Config{
			Environment: Production,
			Partner:     Worldline,
		}
		u, err := cfg.VPOSXMLURL()
		if err != nil {
			t.Fatal(err)
		}
		if u.Scheme != "https" || u.Host != "eurocommerce.cardlink.gr" {
			t.Fatalf("got %s", u.String())
		}
	})
}
