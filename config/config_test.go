package config

import (
	"bytes"
	"os"
	"testing"
)

func TestMigration(t *testing.T) {
	cwd, _ := os.Getwd()
	defer os.Chdir(cwd)
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	old := []byte(`{"cas_login":{"password":"secret"},"newjw_login":{"password":"secret"},"smtp_email":{"host":"mail.example","password":"secret"},"cookies":{"JSESSIONID":"secret"},"course":{"B":"1","A":"0"}}`)
	if err := os.WriteFile("config.json", old, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile("config.json")
	if err != nil || bytes.Contains(saved, []byte("secret")) || c.Course.Keys()[0] != "B" || c.SmtpEmail.Host != "mail.example" {
		t.Fatal("migration failed")
	}
}
