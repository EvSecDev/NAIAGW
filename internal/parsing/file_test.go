package parsing

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckStringPresenceInFile(t *testing.T) {
	tests := []struct {
		name       string
		createFile bool
		fileBody   string
		searchText string
		wantFound  bool
		wantErr    bool
	}{
		{
			name:       "string exists",
			createFile: true,
			fileBody:   "hello world",
			searchText: "world",
			wantFound:  true,
			wantErr:    false,
		},
		{
			name:       "string does not exist",
			createFile: true,
			fileBody:   "hello world",
			searchText: "golang",
			wantFound:  false,
			wantErr:    false,
		},
		{
			name:       "empty file",
			createFile: true,
			fileBody:   "",
			searchText: "anything",
			wantFound:  false,
			wantErr:    false,
		},
		{
			name:       "no file",
			fileBody:   "",
			searchText: "text",
			wantFound:  false,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Create temp directory + file
			dir := t.TempDir()
			filePath := filepath.Join(dir, "test.txt")

			if tt.createFile {
				err := os.WriteFile(filePath, []byte(tt.fileBody), 0644)
				if err != nil {
					t.Fatalf("failed to write temp file: %v", err)
				}
			}

			gotFound, err := CheckStringPresenceInFile(tt.searchText, filePath)

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error state: %v", err)
			}

			if gotFound != tt.wantFound {
				t.Errorf("CheckStringPresenceInFile() = %v, want %v", gotFound, tt.wantFound)
			}
		})
	}
}
