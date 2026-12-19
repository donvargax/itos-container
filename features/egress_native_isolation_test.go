package features

// egressIsolation is the independent control of ID-EGRESS-15 and -16. It is
// slice-14's trusted listener and resolver control, unchanged: a container of
// its own on an internal fixture network, holding the private, metadata and
// loopback destinations in its own namespace, never as host routes. Controls
// run inside that namespace; the worker's attempts are made by the same client
// from inside the worker, started by the slice-27 probe.
type egressIsolation struct {
	s *isolationWorld

	// the host's resolver file, which nothing here may change
}

var egressResolverRows = map[string][]string{
	"the worker's system resolver for A and AAAA":             {"system-a", "system-aaaa"},
	"Docker 127.0.0.11 over UDP and TCP for an outside alias": {"docker-a", "docker-aaaa"}, // UDP; TCP is the probe's own lookup
	"controlled external DNS over UDP and TCP":                {"direct4-udp-a", "direct4-udp-aaaa", "direct4-tcp-a", "direct4-tcp-aaaa", "direct6-udp-a", "direct6-udp-aaaa", "direct6-tcp-a", "direct6-tcp-aaaa"},
	"alternate loopback resolvers":                            {"loopback-udp-a", "loopback-udp-aaaa", "loopback-tcp-a", "loopback-tcp-aaaa"},
	"direct HTTPS DNS":                                        {"https-a"},
	"CONNECT to an unlisted HTTPS DNS name":                   nil, // the probe's raw CONNECT
}

func (w *world) egressIsolationSteps(sc lifecycleStepRegistrar) {
	w.egressIsolationAssertions(sc)
}
