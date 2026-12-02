package accounts

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
	"yuntools/internal/cloud"
)

const (
	exportFormatVersion = 1
	exportHeader        = "YTACCT-EXPORT-V1"
	minExportPassword   = 6
)

type encryptedExportBundle struct {
	Version    int    `json:"version"`
	KDF        string `json:"kdf"`
	Salt       string `json:"salt"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

type exportPayload struct {
	Version    int             `json:"version"`
	ExportedAt time.Time       `json:"exportedAt"`
	Accounts   []cloud.Account `json:"accounts"`
}

func deriveExportKey(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
}

func ExportEncrypted(list []cloud.Account, password string) ([]byte, error) {
	if len(list) == 0 {
		return nil, errors.New("没有可导出的云账号")
	}
	if len(password) < minExportPassword {
		return nil, errors.New("迁移密码至少需要 6 个字符")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key := deriveExportKey(password, salt)
	defer clear(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	plain, err := json.Marshal(exportPayload{
		Version:    exportFormatVersion,
		ExportedAt: time.Now().UTC(),
		Accounts:   list,
	})
	if err != nil {
		return nil, err
	}
	defer clear(plain)

	sealed := aead.Seal(nil, nonce, plain, []byte(exportHeader))
	bundle := encryptedExportBundle{
		Version:    exportFormatVersion,
		KDF:        "argon2id",
		Salt:       base64.StdEncoding.EncodeToString(salt),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
		Ciphertext: base64.StdEncoding.EncodeToString(sealed),
	}
	return json.MarshalIndent(bundle, "", "  ")
}

func ImportEncrypted(data []byte, password string) ([]cloud.Account, error) {
	if password == "" {
		return nil, errors.New("请输入解密密码")
	}
	var bundle encryptedExportBundle
	if err := json.Unmarshal(data, &bundle); err != nil {
		return nil, errors.New("无效的账号备份文件")
	}
	if bundle.Version != exportFormatVersion || bundle.KDF != "argon2id" {
		return nil, errors.New("不支持的账号备份文件版本")
	}
	salt, err := base64.StdEncoding.DecodeString(bundle.Salt)
	if err != nil || len(salt) != 16 {
		return nil, errors.New("账号备份文件格式损坏")
	}
	nonce, err := base64.StdEncoding.DecodeString(bundle.Nonce)
	if err != nil {
		return nil, errors.New("账号备份文件格式损坏")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(bundle.Ciphertext)
	if err != nil {
		return nil, errors.New("账号备份文件格式损坏")
	}
	key := deriveExportKey(password, salt)
	defer clear(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(nonce) != aead.NonceSize() {
		return nil, errors.New("账号备份文件格式损坏")
	}
	plain, err := aead.Open(nil, nonce, ciphertext, []byte(exportHeader))
	if err != nil {
		return nil, errors.New("密码错误或备份文件已损坏")
	}
	defer clear(plain)

	var payload exportPayload
	if err := json.Unmarshal(plain, &payload); err != nil || payload.Version != exportFormatVersion {
		return nil, errors.New("账号备份内容无效")
	}
	out := make([]cloud.Account, 0, len(payload.Accounts))
	for _, a := range payload.Accounts {
		a.Name = strings.TrimSpace(a.Name)
		a.Provider = cloud.NormalizeProvider(a.Provider)
		a.Region = strings.TrimSpace(a.Region)
		a.AccessKeyID = strings.TrimSpace(a.AccessKeyID)
		if !cloud.SupportedProvider(a.Provider) || a.Name == "" || a.AccessKeyID == "" || strings.TrimSpace(a.AccessKeySecret) == "" {
			continue
		}
		out = append(out, a)
	}
	if len(out) == 0 {
		return nil, errors.New("备份文件中没有有效的云账号")
	}
	return out, nil
}

func (m *Manager) Import(imported []cloud.Account) (added int, skipped int, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	profiles, err := m.load()
	if err != nil {
		return 0, 0, err
	}
	seen := make(map[string]bool, len(profiles))
	for _, p := range profiles {
		seen[cloud.NormalizeProvider(p.Provider)+"|"+p.AccessKeyID+"|"+p.Name] = true
	}
	for _, a := range imported {
		a.Name = strings.TrimSpace(a.Name)
		a.Provider = cloud.NormalizeProvider(a.Provider)
		a.Region = strings.TrimSpace(a.Region)
		a.AccessKeyID = strings.TrimSpace(a.AccessKeyID)
		if !cloud.SupportedProvider(a.Provider) || a.Name == "" || a.AccessKeyID == "" || strings.TrimSpace(a.AccessKeySecret) == "" {
			skipped++
			continue
		}
		dupKey := a.Provider + "|" + a.AccessKeyID + "|" + a.Name
		if seen[dupKey] {
			skipped++
			continue
		}
		id := make([]byte, 16)
		if _, err = rand.Read(id); err != nil {
			return 0, 0, err
		}
		a.ID = stringHex(id)
		if a.CreatedAt.IsZero() {
			a.CreatedAt = time.Now().UTC()
		}
		profiles = append(profiles, a)
		seen[dupKey] = true
		added++
	}
	if added == 0 {
		return 0, skipped, nil
	}
	data, err := json.Marshal(profiles)
	if err != nil {
		return 0, 0, err
	}
	defer clear(data)
	if err = m.store.Put(profilesKey, data); err != nil {
		return 0, 0, err
	}
	return added, skipped, nil
}

func stringHex(b []byte) string {
	const hextable = "0123456789abcdef"
	dst := make([]byte, len(b)*2)
	for i, v := range b {
		dst[i*2] = hextable[v>>4]
		dst[i*2+1] = hextable[v&0x0f]
	}
	return string(dst)
}
