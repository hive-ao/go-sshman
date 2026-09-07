// @author Seok Kyun. Choi.
// @since 2026-08-14
package keychain

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const service = "sshman"

// Key returns the OS keychain lookup key for a Host/Tunnel entry.
// kind is "host" or "tunnel"; env/name identify the entry (same uniqueness
// scope as config.Store's Env+Name pair).
func Key(kind, env, name string) string {
	return kind + ":" + env + ":" + name
}

// Set stores password under key in the OS keychain.
func Set(key, password string) error {
	return keyring.Set(service, key, password)
}

// Get looks up the password stored under key.
// ok is false (err nil) when nothing is stored for key.
func Get(key string) (password string, ok bool, err error) {
	v, err := keyring.Get(service, key)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return "", false, nil
		}
		return "", false, err
	}
	return v, true, nil
}

// Delete removes the password stored under key, if any.
// Deleting a non-existent key is not an error.
func Delete(key string) error {
	err := keyring.Delete(service, key)
	if err != nil && errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

// SaveWithMigration stores pw under the (kind, newEnv, newName) key. When the
// entry was renamed (oldName differs from newName, or oldEnv from newEnv) and
// a secret already exists under the old (kind, oldEnv, oldName) key, it is
// moved to the new key so a rename without retyping the password doesn't
// silently lose it. oldName == "" means there is no previous entry (add, not
// edit). Returns a warning to surface on keychain failure, or "" otherwise.
func SaveWithMigration(kind, oldEnv, oldName, newEnv, newName, pw string) (warning string) {
	newKey := Key(kind, newEnv, newName)
	if oldName != "" {
		oldKey := Key(kind, oldEnv, oldName)
		if oldKey != newKey {
			if existing, ok, _ := Get(oldKey); ok {
				_ = Delete(oldKey)
				if pw == "" {
					pw = existing
				}
			}
		}
	}
	if pw == "" {
		return ""
	}
	if err := Set(newKey, pw); err != nil {
		return "비밀번호 저장 실패: " + err.Error()
	}
	return ""
}
