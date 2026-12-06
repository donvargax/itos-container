package domain

import (
	"slices"
	"strconv"
	"strings"

	manifest "github.com/donvargax/itos-container/internal/engine/manifest/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func compatibleAPI(v port.Version) bool {
	minimum, a := apiNumber(v.Minimum)
	maximum, b := apiNumber(v.Maximum)
	used, c := apiNumber(v.Negotiated)
	sdkMin, d := apiNumber(v.SDKMinimum)
	sdkMax, e := apiNumber(v.SDKMaximum)
	return a && b && c && d && e && minimum <= maximum && sdkMin <= sdkMax && used >= minimum && used <= maximum && used >= sdkMin && used <= sdkMax
}

func apiNumber(value string) (int, bool) {
	major, minor, ok := strings.Cut(value, ".")
	if !ok || major != "1" || !decimal(minor) {
		return 0, false
	}
	n, err := strconv.Atoi(minor)
	return n, err == nil
}

func validImageID(id string) bool {
	digest, ok := strings.CutPrefix(id, "sha256:")
	return ok && len(digest) == 64 && strings.Trim(digest, "0123456789abcdef") == ""
}

// lookupImage inspects the reference. Only when the engine answers it with not
// found does it inspect once more by the reference's own digest, read as an image
// ID: a locally built image has no RepoDigests but is pinned by its content ID.
func (i Inspector) lookupImage(session port.Session, reference string) (port.Image, port.Failure) {
	image, failure := session.Image(reference)
	if failure != port.ImageMissing {
		return image, failure
	}
	_, id, ok := strings.Cut(i.Digests.Canonical(reference), "@")
	if !ok || !validImageID(id) {
		return image, failure
	}
	return session.Image(id)
}

// attests reports whether the image's RepoDigests hold the reference's digest.
func (i Inspector) attests(image port.Image, reference string) bool {
	wanted := i.Digests.Canonical(reference)
	return wanted != "" && slices.ContainsFunc(image.RepoDigests, func(value string) bool {
		return i.Digests.Canonical(value) == wanted
	})
}

func (i Inspector) imageIssues(image port.Image, request manifest.Settings, engine string) []port.Issue {
	var issues []port.Issue
	if image.OS != "linux" || !port.AcceptedArchitecture(image.Architecture) || image.Architecture != engine {
		issues = append(issues, port.Issue{Kind: port.ImagePlatform, Subject: request.Image})
	}
	return issues
}

func decimal(value string) bool { return value != "" && strings.Trim(value, "0123456789") == "" }
