package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"

	approvalcanonical "github.com/donvargax/itos-container/internal/engine/approval/canonical"
	approvaldomain "github.com/donvargax/itos-container/internal/engine/approval/domain"
	inspection "github.com/donvargax/itos-container/internal/slices/doctor/inspection"

	readinessdisk "github.com/donvargax/itos-container/internal/engine/readiness/disk"
	readinessport "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// errProject is every refusal of --project: the named path must pass the inspection a command's
// own checkout passes.
var errProject = errors.New("--project must be the absolute path of a checkout")

// projectIdentity is the identity of the main clone a caller names, or nil when none is named. The
// path is pinned and inspected as a command's own checkout is, then released: only its identity
// is kept, as the key the approval is stored under.
func projectIdentity(path string) (*readinessport.CheckoutIdentity, error) {
	if path == "" {
		return nil, nil
	}
	if !filepath.IsAbs(path) {
		return nil, errProject
	}
	checkout := &readinessdisk.Checkout{}
	defer checkout.Close()
	if checkout.Pin(path) != readinessport.None {
		return nil, errProject
	}
	identity, failure := checkout.Inspect()
	if failure != readinessport.None {
		return nil, errProject
	}
	return &identity, nil
}

// namedProject is the identity approvalServices was given, if any.
func namedProject(named []*readinessport.CheckoutIdentity) *readinessport.CheckoutIdentity {
	if len(named) == 0 {
		return nil
	}
	return named[0]
}

// selectedProject is the key of the checkout the caller selected for a run: the named main clone,
// or the run's own checkout. It comes from the caller's own words and a fresh inspection, never
// from the approved settings it is held against.
func selectedProject(service approvaldomain.Service, named *readinessport.CheckoutIdentity) string {
	identity := named
	if identity == nil {
		own, err := projectIdentity(service.Readiness.(inspection.Readiness).Input.Root)
		if err != nil || own == nil {
			return ""
		}
		identity = own
	}
	return approvalcanonical.JSON{}.Project(*identity, strconv.Itoa(os.Geteuid()))
}
