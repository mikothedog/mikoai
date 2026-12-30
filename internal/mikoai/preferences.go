package mikoai

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"
)

const maxModelName = 512

func validModelPreference(name string) bool {
	return name != "" && len(name) <= maxModelName && strings.TrimSpace(name) == name &&
		strings.IndexFunc(name, unicode.IsControl) == -1
}

// LoadModelPreference returns an empty preference when the file is unavailable.
func LoadModelPreference() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	f, err := os.OpenFile(filepath.Join(dir, "mikoai", "preferred-model"), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(f, maxModelName+2))
	name := strings.TrimSuffix(string(data), "\n")
	if err != nil || !validModelPreference(name) {
		return ""
	}
	return name
}

// SaveModelPreference atomically replaces the one small preference file.
func SaveModelPreference(name string) error {
	if !validModelPreference(name) {
		return errors.New("invalid model preference")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "mikoai")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".preferred-model-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := io.WriteString(f, name+"\n")
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(dir, "preferred-model"))
}
