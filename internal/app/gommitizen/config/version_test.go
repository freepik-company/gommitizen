package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNewConfigVersion(t *testing.T) {
	dirPath := "/tmp"
	version := "1.0.0"
	commit := "abc123"
	alias := "v"

	v := NewConfigVersion(dirPath, version, commit, alias)

	if v.dirPath != dirPath {
		t.Errorf("expected path %s, got %s", dirPath, v.dirPath)
	}
	if v.Version != version {
		t.Errorf("expected version %s, got %s", version, v.Version)
	}
	if v.Commit != commit {
		t.Errorf("expected commit %s, got %s", commit, v.Commit)
	}
	if v.Alias != alias {
		t.Errorf("expected prefix %s, got %s", alias, v.Alias)
	}
	if len(v.VersionFiles) != 0 {
		t.Errorf("expected empty VersionFiles, got %v", v.VersionFiles)
	}
}

func TestUpdateVersionOfFiles(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		substring    string
		newVersion   string
		wantContent  string
		wantMatched  bool
		wantModified bool
	}{
		{
			name:         "unquoted YAML value",
			content:      "image: myapp\n  tag: 0.8.2\nreplicas: 3\n",
			substring:    "tag",
			newVersion:   "0.9.0",
			wantContent:  "image: myapp\n  tag: 0.9.0\nreplicas: 3\n",
			wantMatched:  true,
			wantModified: true,
		},
		{
			name:         "double-quoted YAML value",
			content:      "image: myapp\n  tag: \"0.8.2\"\nreplicas: 3\n",
			substring:    "tag",
			newVersion:   "0.9.0",
			wantContent:  "image: myapp\n  tag: \"0.9.0\"\nreplicas: 3\n",
			wantMatched:  true,
			wantModified: true,
		},
		{
			name:         "single-quoted YAML value",
			content:      "image: myapp\n  tag: '0.8.2'\nreplicas: 3\n",
			substring:    "tag",
			newVersion:   "0.9.0",
			wantContent:  "image: myapp\n  tag: '0.9.0'\nreplicas: 3\n",
			wantMatched:  true,
			wantModified: true,
		},
		{
			name:         "no match returns false",
			content:      "image: myapp\nreplicas: 3\n",
			substring:    "tag",
			newVersion:   "0.9.0",
			wantContent:  "image: myapp\nreplicas: 3\n",
			wantMatched:  false,
			wantModified: false,
		},
		{
			name:         "same version returns false",
			content:      "  tag: 0.9.0\n",
			substring:    "tag",
			newVersion:   "0.9.0",
			wantContent:  "  tag: 0.9.0\n",
			wantMatched:  true,
			wantModified: false,
		},
		{
			name:         "equals sign separator",
			content:      "version = 1.2.3\n",
			substring:    "version",
			newVersion:   "1.3.0",
			wantContent:  "version = 1.3.0\n",
			wantMatched:  true,
			wantModified: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpFile := filepath.Join(t.TempDir(), "testfile.yaml")
			err := os.WriteFile(tmpFile, []byte(tt.content), 0644)
			if err != nil {
				t.Fatalf("failed to write temp file: %v", err)
			}

			matched, modified, err := updateVersionOfFiles(tmpFile, tt.substring, tt.newVersion)
			if err != nil {
				t.Fatalf("updateVersionOfFiles() error = %v", err)
			}
			if matched != tt.wantMatched {
				t.Errorf("updateVersionOfFiles() matched = %v, want %v", matched, tt.wantMatched)
			}
			if modified != tt.wantModified {
				t.Errorf("updateVersionOfFiles() modified = %v, want %v", modified, tt.wantModified)
			}

			got, err := os.ReadFile(tmpFile)
			if err != nil {
				t.Fatalf("failed to read result file: %v", err)
			}
			if string(got) != tt.wantContent {
				t.Errorf("file content = %q, want %q", string(got), tt.wantContent)
			}
		})
	}
}

func TestUpdateVersionWithVersionFiles(t *testing.T) {
	tempDir := t.TempDir()

	// Create a YAML file with a quoted version
	yamlContent := "image: myapp\n  tag: \"1.0.0\"\n"
	yamlPath := filepath.Join(tempDir, "values.yaml")
	err := os.WriteFile(yamlPath, []byte(yamlContent), 0644)
	if err != nil {
		t.Fatalf("failed to write yaml file: %v", err)
	}

	// Create a ConfigVersion pointing to the YAML file
	cv := &ConfigVersion{
		dirPath:      tempDir,
		Version:      "1.0.0",
		Commit:       "abc123",
		VersionFiles: []string{"values.yaml:tag"},
		Alias:        "test",
	}
	// Save the .version.json so UpdateVersion can re-save it
	data, err := json.MarshalIndent(cv, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal config: %v", err)
	}
	err = os.WriteFile(filepath.Join(tempDir, defaultFileName), data, 0644)
	if err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	modifiedFiles, err := cv.UpdateVersion("2.0.0", "def456")
	if err != nil {
		t.Fatalf("UpdateVersion() error = %v", err)
	}

	// Should include both .version.json and values.yaml
	if len(modifiedFiles) != 2 {
		t.Fatalf("expected 2 modified files, got %d: %v", len(modifiedFiles), modifiedFiles)
	}

	// Verify the YAML file was actually updated
	got, err := os.ReadFile(yamlPath)
	if err != nil {
		t.Fatalf("failed to read yaml file: %v", err)
	}
	expected := "image: myapp\n  tag: \"2.0.0\"\n"
	if string(got) != expected {
		t.Errorf("yaml content = %q, want %q", string(got), expected)
	}
}

func TestUpdateVersionNoMatchExcludedFromModified(t *testing.T) {
	tempDir := t.TempDir()

	// Create a YAML file WITHOUT a matching key
	yamlContent := "image: myapp\nreplicas: 3\n"
	yamlPath := filepath.Join(tempDir, "values.yaml")
	err := os.WriteFile(yamlPath, []byte(yamlContent), 0644)
	if err != nil {
		t.Fatalf("failed to write yaml file: %v", err)
	}

	cv := &ConfigVersion{
		dirPath:      tempDir,
		Version:      "1.0.0",
		Commit:       "abc123",
		VersionFiles: []string{"values.yaml:tag"},
		Alias:        "test",
	}
	data, err := json.MarshalIndent(cv, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal config: %v", err)
	}
	err = os.WriteFile(filepath.Join(tempDir, defaultFileName), data, 0644)
	if err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	modifiedFiles, err := cv.UpdateVersion("2.0.0", "def456")
	if err != nil {
		t.Fatalf("UpdateVersion() error = %v", err)
	}

	// Should only include .version.json, NOT values.yaml
	if len(modifiedFiles) != 1 {
		t.Fatalf("expected 1 modified file, got %d: %v", len(modifiedFiles), modifiedFiles)
	}
}

func TestRead(t *testing.T) {
	// Crear un archivo JSON temporal
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, defaultFileName)
	versionData := ConfigVersion{
		Version:      "1.0.0",
		Commit:       "abc123",
		VersionFiles: []string{"file1", "file2"},
		Alias:        "v",
	}
	data, err := json.Marshal(versionData)
	if err != nil {
		t.Fatalf("failed to marshal version data: %v", err)
	}
	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	// Leer el archivo JSON usando la función Read
	v, err := ReadConfigVersion(filePath)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	// Verificar los resultados
	expected := &ConfigVersion{
		dirPath:      tempDir,
		Version:      "1.0.0",
		Commit:       "abc123",
		VersionFiles: []string{"file1", "file2"},
		Alias:        "v",
	}
	if !reflect.DeepEqual(v, expected) {
		t.Errorf("Read() = %v, want %v", v, expected)
	}
}

func TestSaveNewPreservesExistingConfig(t *testing.T) {
	v := NewConfigVersion(t.TempDir(), "1.0.0", "first", "alias")
	if err := v.SaveNew(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(v.GetFilePath())
	if err != nil {
		t.Fatal(err)
	}
	v.Version = "2.0.0"
	if err := v.SaveNew(); !errors.Is(err, os.ErrExist) {
		t.Fatalf("want already exists, got %v", err)
	}
	after, err := os.ReadFile(v.GetFilePath())
	if err != nil || string(before) != string(after) {
		t.Fatalf("config changed: %q, %v", after, err)
	}
	if err := v.Save(); err != nil {
		t.Fatal(err)
	}
	saved, err := ReadConfigVersion(v.GetFilePath())
	if err != nil || saved.Version != "2.0.0" {
		t.Fatalf("replacement: %+v, %v", saved, err)
	}
}

type failingConfigFile struct {
	*os.File
	writeErr error
	closeErr error
}

func (f failingConfigFile) Write(data []byte) (int, error) {
	if f.writeErr != nil {
		n, err := f.File.Write(data[:1])
		if err != nil {
			return n, err
		}
		return n, f.writeErr
	}
	return f.File.Write(data)
}

func (f failingConfigFile) Close() error {
	if err := f.File.Close(); err != nil {
		return err
	}
	return f.closeErr
}

func TestFailedConfigSave(t *testing.T) {
	failure := errors.New("simulated I/O error")
	for _, tc := range []struct {
		name     string
		flags    int
		writeErr error
		closeErr error
	}{
		{"partial write", os.O_EXCL, failure, nil},
		{"close", os.O_EXCL, nil, failure},
		{"non-exclusive", os.O_TRUNC, failure, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := NewConfigVersion(t.TempDir(), "1.0.0", "first", "alias")
			path := v.GetFilePath()
			flags := os.O_WRONLY | os.O_CREATE | tc.flags
			f, err := os.OpenFile(path, flags, 0644)
			if err != nil {
				t.Fatal(err)
			}
			file := failingConfigFile{File: f, writeErr: tc.writeErr, closeErr: tc.closeErr}
			if err := v.writeAndClose(file, []byte("{}"), flags); !errors.Is(err, failure) {
				t.Fatalf("expected original error, got %v", err)
			}
			if tc.flags == os.O_TRUNC {
				if _, err := os.Stat(path); err != nil {
					t.Fatalf("non-exclusive save removed config: %v", err)
				}
				return
			}
			if err := v.SaveNew(); err != nil {
				t.Fatalf("retry after failed save: %v", err)
			}
		})
	}
}
