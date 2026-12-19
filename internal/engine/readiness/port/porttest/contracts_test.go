package porttest

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func TestEngineContract(t *testing.T) {
	EngineContract(t, func(s *Session) (port.Engine, string, string) { return &Engine{Session: s}, s.Address, "/checkout" })
}

func TestCatalogEngineContract(t *testing.T) {
	CatalogEngineContract(t, func(s *Session) (port.CatalogEngine, string) {
		return &Engine{Session: s}, s.Address
	})
}

func TestCheckoutContract(t *testing.T) {
	CheckoutContract(t, func() (port.Checkout, port.CheckoutIdentity, func()) {
		identity := port.CheckoutIdentity{Root: "/checkout", Device: "1", Inode: "2", GitDevice: "1", GitInode: "3"}
		c := &Checkout{Identity: identity}
		return c, identity, func() { c.Changed = true }
	})
}

func TestCheckoutIndependenceContract(t *testing.T) {
	CheckoutIndependenceContract(t, func() (port.Checkout, string, func(string)) {
		c := &Checkout{Identity: port.CheckoutIdentity{Root: "/checkout"}, LinkCounts: map[string]uint64{"nested/file": 1}}
		return c, c.Identity.Root, func(change string) {
			c.Unreadable = change == "unavailable"
			c.LinkCounts["nested/file"] = 1
			if change == "shared" {
				c.LinkCounts["nested/file"] = 2
			}
		}
	})
}

func TestCheckoutScanCapsFakeContract(t *testing.T) {
	CheckoutScanCapsContract(t, func() (port.Checkout, string, func(string)) {
		c := &Checkout{Identity: port.CheckoutIdentity{Root: "/checkout"}, LinkCounts: map[string]uint64{"nested/file": 1}}
		return c, c.Identity.Root, func(change string) {
			c.InspectCaps, c.UnchangedCaps = 0, 0
			if change != "clean" {
				c.InspectCaps, c.UnchangedCaps = port.ScanDepth, port.ScanDepth
			}
			c.LinkCounts["nested/file"] = 1
			if change == "deep shared" {
				c.LinkCounts["nested/file"] = 2
			}
		}
	})
}

func TestObjectStoreLinkScope(t *testing.T) {
	for _, tc := range []struct {
		path   string
		exempt bool
	}{
		{".git/objects/file", true},
		{".git/objects/aa/object", true},
		{".git/objects/pack/pack.pack", true},
		{".git/objects/info/packs", true},
		{".git/objects/deep/nested/object", true},
		{".git/HEAD", false},
		{".git/config", false},
		{".git/hooks/pre-commit", false},
		{".git/refs/heads/main", false},
		{".git/modules/x/objects/aa/object", false},
		{"src/.git/objects/aa/object", false},
		{"objects/aa/object", false},
		{"vendor/objects/aa/object", false},
		{".git/objects.old/aa/object", false},
		{".Git/objects/aa/object", false},
		{".git/Objects/aa/object", false},
		{"node_modules/.pnpm/package/file", false},
		{"src/file", false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			c := &Checkout{Identity: port.CheckoutIdentity{Root: "/checkout"}, LinkCounts: map[string]uint64{tc.path: 1}}
			t.Cleanup(c.Close)
			if failure := c.Pin(c.Identity.Root); failure != port.None {
				t.Fatal(failure)
			}
			if _, failure := c.Inspect(); failure != port.None || !c.Unchanged() {
				t.Fatal("independent file refused", failure)
			}
			c.LinkCounts[tc.path] = 2
			want := port.CheckoutHardlink
			if tc.exempt {
				want = port.None
			}
			if _, failure := c.Inspect(); failure != want {
				t.Fatalf("shared file: got %v, want %v", failure, want)
			}
			if c.Unchanged() != tc.exempt {
				t.Fatal("recheck disagrees with object-store scope")
			}
			c.Unreadable = true
			if _, failure := c.Inspect(); failure != port.CheckoutUnavailable || c.Unchanged() {
				t.Fatal("unreadable checkout admitted", failure)
			}
		})
	}
}
