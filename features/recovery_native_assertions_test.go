package features

import (
	"errors"
	"path/filepath"
)

type recoveryReport struct {
	Schema   int               `json:"schema"`
	OK       bool              `json:"ok"`
	Problems []recoveryProblem `json:"problems"`
	Sessions []recoveryEntry   `json:"sessions"`
}
type recoveryProblem struct {
	Rule, Message, Fix, Session string
	Exit                        int
}
type recoveryEntry struct {
	ID, Project, Fingerprint, State, Resource, Controller, Cleanup, Anchor string
	MountDetector                                                          string   `json:"mount_detector,omitempty"`
	WorkloadExit                                                           *int     `json:"workload_exit"`
	StopCandidate                                                          bool     `json:"stop_candidate"`
	Retry                                                                  []string `json:"retry"`
}

func recoveryDurableFile(path string, want map[string]any, processes []*recoveryProcess) error {
	final, err := sessionReadRecord(path)
	if err != nil {
		return err
	}
	if final.Mode != 0600 || !recoveryJSONEqual(final.Bytes, want) {
		return errors.New("cleanup did not retain its exact protected completion record")
	}
	for _, process := range processes {
		events, err := recoveryReadSyncs(process.journal)
		if err != nil {
			return err
		}
		fileSynced := false
		for _, event := range events {
			if !event.Directory && event.Inode == final.Inode && recoveryJSONEqual(event.Data, want) {
				fileSynced = true
			}
			if fileSynced && event.Directory && event.Path == filepath.Dir(path) && event.Files[filepath.Base(path)] == final.Inode {
				return nil
			}
		}
	}
	return errors.New("no successful file fsync followed by publication-directory fsync proved the visible completion inode durable")
}
