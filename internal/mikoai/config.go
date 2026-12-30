package mikoai

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	DefaultPort        = "8765"
	ServerShutdownWait = 3 * time.Second
)

// LoadTinyFish returns nil without error when web tools aren't configured.
func LoadTinyFish() (*TinyFish, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "mikoai", "tinyfish.key"), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("tinyfish.key must be a private regular file (chmod 600)")
	}
	data, err := io.ReadAll(io.LimitReader(f, 1025))
	if err != nil {
		return nil, err
	}
	key := strings.TrimSpace(string(data))
	if len(data) > 1024 || key == "" || strings.IndexFunc(key, func(r rune) bool { return r < '!' || r > '~' }) >= 0 {
		return nil, errors.New("invalid tinyfish.key: expected one API key")
	}
	return newTinyFish(key), nil
}
