package store

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ChangePassword re-derives the workspace key from newPwd. In a plain
// workspace only the salt and verifier are replaced; in an encrypted one every
// sealed note and payload is re-encrypted first, then the metadata moves.
func (w *Workspace) ChangePassword(oldPwd, newPwd string) error {
	if strings.TrimSpace(newPwd) == "" {
		return errors.New("新密码不能为空")
	}
	salt, err := base64.StdEncoding.DecodeString(w.Meta.Salt)
	if err != nil {
		return errors.New("tbase.json 中的 salt 无效")
	}
	oldKey := deriveKey(oldPwd, salt)
	if subtle.ConstantTimeCompare([]byte(verifyValue(oldKey)), []byte(w.Meta.Verify)) != 1 {
		return errors.New("旧密码不正确")
	}

	newSalt := make([]byte, 16)
	if _, err := rand.Read(newSalt); err != nil {
		return err
	}
	newKey := deriveKey(newPwd, newSalt)

	if w.Meta.Encrypted {
		if err := w.rekey(oldKey, newKey); err != nil {
			return err
		}
	}

	w.key = newKey
	w.Meta.Salt = base64.StdEncoding.EncodeToString(newSalt)
	w.Meta.Verify = verifyValue(newKey)
	return w.saveMeta()
}

// rekey decrypts every sealed file with oldKey and writes it back sealed with
// newKey. The new bytes are staged in ".rekey" files first, so a failed run
// leaves the workspace readable with the old password.
func (w *Workspace) rekey(oldKey, newKey []byte) error {
	var sealed []string
	err := filepath.WalkDir(w.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// copied document payloads are not encrypted
			if d.Name() == docsDir && p != w.Root {
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case secureNoteExt, linkExt, docExt:
			sealed = append(sealed, p)
		}
		return nil
	})
	if err != nil {
		return err
	}

	staged := make([]string, 0, len(sealed))
	cleanup := func() {
		for _, t := range staged {
			_ = os.Remove(t)
		}
	}
	for _, p := range sealed {
		blob, err := os.ReadFile(p)
		if err != nil {
			cleanup()
			return err
		}
		plain, err := openWith(oldKey, blob)
		if err != nil {
			cleanup()
			return err
		}
		out, err := sealWith(newKey, plain)
		if err != nil {
			cleanup()
			return err
		}
		tmp := p + ".rekey"
		if err := os.WriteFile(tmp, out, 0o644); err != nil {
			cleanup()
			return err
		}
		staged = append(staged, tmp)
	}

	// every file is sealed under the new key now; swap them in
	for i, p := range sealed {
		if err := os.Rename(staged[i], p); err != nil {
			return err
		}
	}
	return nil
}
