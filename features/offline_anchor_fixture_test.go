package features

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

type anchorVolume struct {
	name            string
	labels, options map[string]any
	observed        map[string]any
	beforeWorker    bool
}

type anchorWorld struct {
	control        *world
	ready, release chan struct{}

	pid                  int
	original, originalID string

	volumes map[string]*anchorVolume
	before  map[string]any
	held    bool
	nested  bool
}

func anchorIdentity(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	stat := reflect.Indirect(reflect.ValueOf(info.Sys()))
	if !stat.IsValid() || stat.Kind() != reflect.Struct || !stat.FieldByName("Dev").IsValid() || !stat.FieldByName("Ino").IsValid() {
		return "", errors.New("native identity unavailable")
	}
	return fmt.Sprintf("%v:%v", stat.FieldByName("Dev"), stat.FieldByName("Ino")), nil
}

func (w *world) closeAnchor() error {
	if w.anchor == nil {
		return nil
	}
	s := w.anchor
	var err error
	if control := s.control; control != nil {
		err = errors.Join(control.closeOfflineRuntime(), control.closeAnchor(), control.closeSession())
		control.closeDoctor()
	}
	if s.nested {
		err = errors.Join(err, isolationSudo("umount", filepath.Join(s.original, "slice-17-nested")))
	}
	return err
}
