package port

const (
	DetectorVerified    = "verified"
	DetectorExited      = "not observed: worker exited"
	DetectorRootChanged = "not observed: worker root changed"
	DetectorRefused     = "refused"
)

func ValidDetector(value string) bool {
	return value == "" || value == DetectorVerified || value == DetectorExited || value == DetectorRootChanged || value == DetectorRefused
}
