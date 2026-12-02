package accounts

import (
	"bytes"
	"testing"

	"yuntools/internal/cloud"
	"yuntools/internal/keychain"
)

func TestEncryptedExportImportAndMigration(t *testing.T) {
	s1, err := keychain.Open(t.TempDir(), &backend{})
	if err != nil {
		t.Fatal(err)
	}
	defer s1.Close()
	m1 := New(s1)

	if _, err := m1.Save(cloud.Account{Name: "Ali", Provider: cloud.ProviderAliyun, Region: "cn-shanghai", AccessKeyID: "ak1", AccessKeySecret: "sk1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := m1.Save(cloud.Account{Name: "TC", Provider: cloud.ProviderTencent, Region: "ap-seoul", AccessKeyID: "ak2", AccessKeySecret: "sk2"}); err != nil {
		t.Fatal(err)
	}

	list1, err := m1.List()
	if err != nil || len(list1) != 2 {
		t.Fatalf("unexpected list1: %v", err)
	}
	if _, err := ExportEncrypted(list1, "123"); err == nil {
		t.Fatal("expected short password rejection")
	}
	if _, err := ExportEncrypted(nil, "strong-pass"); err == nil {
		t.Fatal("expected empty list rejection")
	}

	blob, err := ExportEncrypted(list1, "migrate-secret-99")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(blob, []byte("sk1")) || bytes.Contains(blob, []byte("sk2")) {
		t.Fatal("exported bundle leaked secret in plaintext")
	}
	if _, err := ImportEncrypted(blob, "wrong-password"); err == nil {
		t.Fatal("expected wrong password failure")
	}

	imported, err := ImportEncrypted(blob, "migrate-secret-99")
	if err != nil || len(imported) != 2 {
		t.Fatalf("import failed: %v", err)
	}

	// Simulate migrating into a fresh vault on another machine
	s2, err := keychain.Open(t.TempDir(), &backend{})
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	m2 := New(s2)

	added, skipped, err := m2.Import(imported)
	if err != nil || added != 2 || skipped != 0 {
		t.Fatalf("unexpected first import: added=%d skipped=%d err=%v", added, skipped, err)
	}
	// Re-importing same bundle skips duplicates cleanly
	added, skipped, err = m2.Import(imported)
	if err != nil || added != 0 || skipped != 2 {
		t.Fatalf("unexpected duplicate import: added=%d skipped=%d err=%v", added, skipped, err)
	}
}
