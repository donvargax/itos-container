package features

func (s *isolationWorld) lossRoutes() error {
	if err := s.networkRoutes(); err != nil {
		return err
	}
	networkPlan := s.config
	networkPlan.Mode = "network"
	if err := s.dnsRoutes(); err != nil {
		return err
	}
	dnsPlan := s.config
	dnsPlan.Mode = "dns"
	s.config.Network, s.config.DNS = &networkPlan, &dnsPlan
	s.config.Routes = append(append([]isolationRoute{}, networkPlan.Routes...), dnsPlan.Routes...)
	return nil
}
