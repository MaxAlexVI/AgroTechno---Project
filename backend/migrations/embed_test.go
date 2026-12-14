package migrations

import "testing"

func TestSQLFilesEmbedded(t *testing.T) {
	for _, name := range []string{"000001_init.up.sql", "000001_init.down.sql"} {
		body, err := FS.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if len(body) == 0 {
			t.Fatalf("%s is empty", name)
		}
	}
}
