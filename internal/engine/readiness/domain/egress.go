package domain

import (
	manifest "github.com/donvargax/itos-container/internal/engine/manifest/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// The negotiated API is a prerequisite, never a substitute for post-create
// verification. The release string takes suffixes and may be absent, so it is
// not read.
func egressVersion(v port.Version) bool {
	api, ok := apiNumber(v.Negotiated)
	return ok && api >= 48
}

// routed is a network mode whose HTTPS goes through the run's own proxy: an allowlist or open.
func routed(mode string) bool { return mode == "allowlist" || mode == "open" }

func (i Inspector) inspectProxy(r *port.Result, session port.Session) {
	image, failure := session.Image(i.ProxyImage)
	if failure != port.None {
		if failure == port.ImageMissing {
			failure = port.EgressImageMissing
		} else {
			failure = port.EgressImage
		}
	} else if !image.ConfigPresent || !validImageID(image.ID) || image.Volumes || !i.attests(image, i.ProxyImage) || len(i.imageIssues(image, manifest.Settings{Image: i.ProxyImage}, r.Engine.Architecture)) != 0 {
		failure = port.EgressImage
	}
	if failure != port.None {
		r.Issues = append(r.Issues, port.Issue{Kind: failure, Subject: i.ProxyImage})
		return
	}
	if i.Executables == nil {
		failure = port.EgressExecutable
	} else {
		observed, f := i.Executables.Observe()
		failure = ProxyExecutable(observed, f, r.Checkout.Root, r.Engine.Architecture)
	}
	if failure != port.None {
		r.Issues = append(r.Issues, port.Issue{Kind: failure})
		return
	}
	r.ProxyImage = &port.ImageIdentity{Reference: i.ProxyImage, ID: image.ID, OS: image.OS, Architecture: image.Architecture}
}
