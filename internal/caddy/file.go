package caddy

import (
	"errors"
	"fmt"
	"github.com/caddy-webui/caddy-webui/internal/config"
	"os"
	"path/filepath"
)

func ReadCaddyfile() (string, error) {
	b, err := os.ReadFile(config.Cfg.Caddy.ConfigPath)
	if os.IsNotExist(err) {
		return "", nil
	}
	return string(b), err
}

func replaceFile(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".caddy-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Apply is serialized by the caller. The undo function compensates a failed DB commit.
func Apply(content string) (func() error, error) {
	if err := ValidateCaddyfile(content); err != nil {
		return nil, fmt.Errorf("配置校验失败: %w", err)
	}
	path := config.Cfg.Caddy.ConfigPath
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	old, err := os.ReadFile(path)
	missing := os.IsNotExist(err)
	if err != nil && !missing {
		return nil, err
	}
	mode := os.FileMode(0644)
	if !missing {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		mode = info.Mode().Perm()
		if err := replaceFile(path+".bak", old, 0600); err != nil {
			return nil, err
		}
	}
	if err := replaceFile(path, []byte(content), mode); err != nil {
		return nil, err
	}
	restore := func() error {
		if missing {
			return os.Remove(path)
		}
		return replaceFile(path, old, mode)
	}
	if err := ReloadCaddy(content); err != nil {
		if rb := restore(); rb != nil {
			return nil, errors.Join(err, fmt.Errorf("配置文件恢复失败: %w", rb))
		}
		return nil, err
	}
	return func() error { return errors.Join(restore(), ReloadCaddy(string(old))) }, nil
}
