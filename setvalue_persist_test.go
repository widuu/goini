package goini

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetValuePersistsToDisk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.ini")
	initial := "[prome]" + string([]byte{10}) + "host = http://localhost" + string([]byte{10}) + "md5 = testvalue" + string([]byte{10})
	if err := os.WriteFile(path, []byte(initial), 0644); err != nil {
		t.Fatal(err)
	}

	conf := SetConfig(path)
	if ok := conf.SetValue("prome", "md5", "newvalue"); !ok {
		t.Fatal("SetValue returned false")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if strings.Contains(body, "md5 = testvalue") && !strings.Contains(body, "md5 = newvalue") {
		t.Fatalf("file was not updated; contents: %s", body)
	}
	if !strings.Contains(body, "md5 = newvalue") {
		t.Fatalf("expected md5 = newvalue on disk; contents: %s", body)
	}
	if !strings.Contains(body, "host = http://localhost") {
		t.Fatalf("expected other keys preserved; contents: %s", body)
	}
}
