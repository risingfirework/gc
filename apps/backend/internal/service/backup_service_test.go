package service

import "testing"

func TestValidBackupID(t *testing.T) {
	if !ValidBackupID("tka-20261205T120000Z-ab12cd") {
		t.Fatal("id backup yang sah ditolak")
	}
	if !ValidBackupID("restore-20261205T120000Z-ab12cd") {
		t.Fatal("id restore yang sah ditolak")
	}
	for _, id := range []string{"", "../secrets", "tka-../passwd", "backup", string(make([]byte, 90))} {
		if ValidBackupID(id) {
			t.Fatalf("id tidak sah diterima: %q", id)
		}
	}
}
