package features

// The feature process exchanges data with the test-only cmd assembly; it never
// imports product packages. These wire structs describe observations, not results
// the fake must return. The fake and production controller execute in the child.
type sessionMemoryObservation struct {
	ID, Name, ImageID, Token, Project, Fingerprint string
	StatePresent                                   bool
	Status                                         string
	Running                                        bool
	PID                                            int
	Started                                        bool
	Mounts, Volumes                                bool
}
type sessionMemoryEvent struct {
	Method, Target string
	Record         map[string]any
	Observation    sessionMemoryObservation
	Status         uint8
	Intent         string
	Writes         []sessionEvent
}
type sessionMemoryOutput struct {
	Store struct {
		Records map[string][]byte
		Events  []sessionEvent
	}
	Engine struct {
		Resources map[string]sessionMemoryObservation
		Events    []sessionMemoryEvent
	}
}
