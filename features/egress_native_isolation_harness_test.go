package features

import (
	"testing"
)

// The resolver rows must name exactly the routes slice-14's control plans, so
// no planned path goes unclaimed by a row and no row claims an unserved one.
func TestEgressResolverRowsCoverThePlannedInventory(t *testing.T) {
	s := &isolationWorld{config: isolationConfig{Resolvers: []string{"192.0.2.53"}}}
	if err := s.dnsRoutes(); err != nil {
		t.Fatal(err)
	}
	claimed := map[string]bool{}
	for _, routes := range egressResolverRows {
		for _, route := range routes {
			claimed[route] = true
		}
	}
	for _, route := range s.config.Routes {
		if !claimed[route.Name] {
			t.Errorf("no row claims the planned route %s", route.Name)
		}
		delete(claimed, route.Name)
	}
	for route := range claimed {
		t.Errorf("a row claims %s, which the control does not plan", route)
	}
}
