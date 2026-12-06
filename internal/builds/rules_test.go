package builds_test

import (
	"archive/zip"
	"bytes"
	"testing"

	"github.com/Polsky75/vyshbuild/internal/builds"
	"github.com/Polsky75/vyshbuild/internal/model"
)

func TestSizeRule(t *testing.T) {
	empty := builds.SizeRule{}.Check(builds.File{Name: "main.go", Size: 0})
	if empty.Status != model.CheckFailed {
		t.Errorf("пустой файл: статус %q", empty.Status)
	}

	filled := builds.SizeRule{}.Check(builds.File{Name: "main.go", Size: 10})
	if filled.Status != model.CheckPassed {
		t.Errorf("непустой файл: статус %q", filled.Status)
	}
}

func TestFormatRule(t *testing.T) {
	cases := map[string]string{
		"main.go":   model.CheckPassed,
		"README.md": model.CheckFailed,
		"data.zip":  model.CheckPassed,
	}
	for name, want := range cases {
		check := builds.FormatRule{}.Check(builds.File{Name: name, Size: 10})
		if check.Status != want {
			t.Errorf("%s: статус %q, ожидался %q", name, check.Status, want)
		}
	}
}

func TestEntryPointRule(t *testing.T) {
	source := builds.File{
		Name:    "main.go",
		Size:    32,
		Content: []byte("package main\n\nfunc main() {}\n"),
	}
	if check := (builds.EntryPointRule{}).Check(source); check.Status != model.CheckPassed {
		t.Errorf("исходник: статус %q, детали %q", check.Status, check.Details)
	}

	readme := builds.File{Name: "README.md", Size: 7, Content: []byte("# hi\n")}
	if check := (builds.EntryPointRule{}).Check(readme); check.Status != model.CheckFailed {
		t.Errorf("README: статус %q", check.Status)
	}
}

func TestEntryPointRuleFindsFileInArchive(t *testing.T) {
	archive := zipArchive(t, map[string]string{
		"README.md":   "# работа",
		"cmd/main.go": "package main\n\nfunc main() {}\n",
	})

	check := builds.EntryPointRule{}.Check(builds.File{
		Name: "work.zip", Size: int64(len(archive)), Content: archive,
	})
	if check.Status != model.CheckPassed {
		t.Errorf("архив: статус %q, детали %q", check.Status, check.Details)
	}
}

func TestManifestRule(t *testing.T) {
	single := builds.ManifestRule{}.Check(builds.File{Name: "main.go", Size: 10})
	if single.Status != model.CheckWarning {
		t.Errorf("одиночный файл: статус %q", single.Status)
	}

	archive := zipArchive(t, map[string]string{
		"go.mod":  "module example.com/work\n",
		"main.go": "package main\n\nfunc main() {}\n",
	})
	withManifest := builds.ManifestRule{}.Check(builds.File{
		Name: "work.zip", Size: int64(len(archive)), Content: archive,
	})
	if withManifest.Status != model.CheckPassed {
		t.Errorf("архив с go.mod: статус %q", withManifest.Status)
	}
}

// zipArchive собирает zip в памяти для тестов.
func zipArchive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	buffer := &bytes.Buffer{}
	writer := zip.NewWriter(buffer)
	for name, content := range files {
		part, err := writer.Create(name)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, err := part.Write([]byte(content)); err != nil {
			t.Fatalf("запись: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return buffer.Bytes()
}
