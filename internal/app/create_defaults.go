package app

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/pixingzoudaiyuexing/Narbe/internal/cloud"
	"github.com/pixingzoudaiyuexing/Narbe/internal/store"
)

const maxCreateQuantity = 10

type createDefaults struct {
	Spec        cloud.Spec `json:"spec"`
	PasswordRef string     `json:"passwordRef,omitempty"`
}

func createDefaultsKey(id string) string { return "create-defaults:" + id }

func (a *App) readCreateDefaults(db interface{ QueryRow(string, ...any) *sql.Row }, id string, revision int) (createDefaults, error) {
	var preset createDefaults
	var encoded string
	key := createDefaultsKey(id)
	err := db.QueryRow(`SELECT s.value FROM settings s JOIN accounts a ON a.id=? AND a.retired=0 AND a.revision=? WHERE s.key=?`, id, revision, key).Scan(&encoded)
	if err != nil {
		return preset, err
	}
	sealed, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return preset, err
	}
	raw, err := a.S.Unseal(sealed, key)
	if err != nil {
		return preset, err
	}
	err = json.Unmarshal(raw, &preset)
	return preset, err
}

func (a *App) createDefaultsAPI(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("accountId")
	if r.Method == http.MethodDelete {
		if _, err := a.S.DB.Exec("DELETE FROM settings WHERE key=?", createDefaultsKey(id)); err != nil {
			fail(w, 500, "无法清除上次创建配置")
			return
		}
		reply(w, 200, map[string]bool{"ok": true})
		return
	}
	var revision int
	if err := a.S.DB.QueryRow("SELECT revision FROM accounts WHERE id=? AND retired=0", id).Scan(&revision); err != nil {
		fail(w, 404, "云账号不存在")
		return
	}
	preset, err := a.readCreateDefaults(a.S.DB, id, revision)
	if errors.Is(err, sql.ErrNoRows) {
		reply(w, 200, nil)
		return
	}
	if err != nil {
		fail(w, 500, "无法读取上次创建配置")
		return
	}
	preset.Spec.Password = ""
	reply(w, 200, preset)
}

func (a *App) resolveCreatePassword(db interface{ QueryRow(string, ...any) *sql.Row }, b *mutation) error {
	if b.ReusePasswordFrom == "" {
		return nil
	}
	if b.Action != "create" || b.Spec.Password != "" {
		return errors.New("已保存密码只能用于创建，且不能同时提供新密码")
	}
	preset, err := a.readCreateDefaults(db, b.AccountID, b.AccountRevision)
	if err != nil || preset.PasswordRef != b.ReusePasswordFrom || preset.Spec.Password == "" {
		return errors.New("已保存的密码已变化，请重新打开创建表单")
	}
	b.Spec.Password = preset.Spec.Password
	return nil
}

func (a *App) rememberCreateDefaults(tx *sql.Tx, b mutation) error {
	s := b.Spec
	preset := createDefaults{Spec: cloud.Spec{
		Region: s.Region, Plan: s.Plan, Image: s.Image, Architecture: s.Architecture,
		Network: s.Network, Group: s.Group, Key: s.Key, SSHPublicKey: s.SSHPublicKey,
		Password: s.Password, Username: s.Username, ManagementCIDR: s.ManagementCIDR,
		IPv6: s.IPv6, Backups: s.Backups, Disk: s.Disk,
	}}
	if s.Firewall != nil {
		firewall := *s.Firewall
		firewall.AllowUnverified = false
		preset.Spec.Firewall = &firewall
	}
	if s.Password != "" {
		preset.PasswordRef = b.ReusePasswordFrom
		if preset.PasswordRef == "" {
			preset.PasswordRef = b.ID
		}
	}
	raw, err := json.Marshal(preset)
	if err != nil {
		return err
	}
	key := createDefaultsKey(b.AccountID)
	sealed, err := a.S.Seal(raw, key)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, base64.RawStdEncoding.EncodeToString(sealed))
	return err
}

func createMember(b mutation, index int) mutation {
	if index == 0 {
		return b
	}
	b.ID = store.Hash(fmt.Sprintf("create-batch:%s:%d", b.ID, index))
	b.Name = fmt.Sprintf("%s-%02d", b.Name, index+1)
	b.Spec.Name, b.ConfirmName = b.Name, b.Name
	b.Quantity, b.RememberCreate = 0, false
	return b
}
