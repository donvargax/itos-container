package features

type offlineTrace struct {
	Operation, ID, Failure string
	Record, Binding        map[string]any
	Argv                   []string
	Observation            sessionMemoryObservation
	Status, Exit           int
	Writes                 []sessionEvent
	Anchor                 map[string]any
	Source                 map[string]any
}

type offlineLaunchWorld struct {
	child       int
	cause       string
	faultActive bool
}
