// Package builds проверяет сдачи на собираемость.
package builds

import (
	"archive/zip"
	"bytes"
	"fmt"
	"path"
	"strings"

	"github.com/Polsky75/vyshbuild/internal/model"
)

// File — то, что видят правила проверки.
type File struct {
	Name    string
	Size    int64
	Content []byte
}

// Rule — одно правило проверки.
//
// Новое правило добавляется отдельным типом, сервис анализа не меняется.
type Rule interface {
	Name() string
	Check(file File) model.Check
}

// DefaultRules возвращает набор правил «проверки на собираемость».
func DefaultRules() []Rule {
	return []Rule{
		SizeRule{},
		FormatRule{},
		EntryPointRule{},
		ManifestRule{},
	}
}

// SizeRule проверяет, что файл не пустой.
type SizeRule struct{}

// Name возвращает имя правила.
func (SizeRule) Name() string { return "file-size" }

// Check проверяет размер.
func (SizeRule) Check(file File) model.Check {
	if file.Size <= 0 {
		return model.Check{
			Name:    "file-size",
			Status:  model.CheckFailed,
			Details: "файл пустой",
		}
	}
	return model.Check{
		Name:    "file-size",
		Status:  model.CheckPassed,
		Details: "размер " + formatSize(file.Size),
	}
}

// FormatRule проверяет, что формат файла похож на исходники или архив.
type FormatRule struct{}

// Name возвращает имя правила.
func (FormatRule) Name() string { return "recognized-format" }

var knownExtensions = []string{
	".go", ".py", ".c", ".h", ".cpp", ".cc", ".hpp", ".java", ".rs",
	".js", ".ts", ".zip", ".tar.gz", ".tgz",
}

// Check проверяет расширение.
func (FormatRule) Check(file File) model.Check {
	if !knownFormat(file.Name) {
		return model.Check{
			Name:    "recognized-format",
			Status:  model.CheckFailed,
			Details: "неизвестный формат " + extension(file.Name),
		}
	}
	return model.Check{
		Name:    "recognized-format",
		Status:  model.CheckPassed,
		Details: "формат " + extension(file.Name),
	}
}

// EntryPointRule ищет входную точку программы.
//
// Для архива правило смотрит все файлы внутри.
type EntryPointRule struct{}

// Name возвращает имя правила.
func (EntryPointRule) Name() string { return "entry-point" }

// Check ищет точку входа.
func (EntryPointRule) Check(file File) model.Check {
	if isArchive(file.Name) {
		entries, err := archiveEntries(file.Content)
		if err != nil {
			return model.Check{
				Name:    "entry-point",
				Status:  model.CheckFailed,
				Details: "архив не читается: " + err.Error(),
			}
		}
		for _, entry := range entries {
			if hasEntryPoint(entry.Name, entry.Content) {
				return model.Check{
					Name:    "entry-point",
					Status:  model.CheckPassed,
					Details: "точка входа в " + entry.Name,
				}
			}
		}
		return model.Check{
			Name:    "entry-point",
			Status:  model.CheckFailed,
			Details: "в архиве нет точки входа",
		}
	}

	if hasEntryPoint(file.Name, file.Content) {
		return model.Check{
			Name:    "entry-point",
			Status:  model.CheckPassed,
			Details: "точка входа в " + file.Name,
		}
	}
	return model.Check{
		Name:    "entry-point",
		Status:  model.CheckFailed,
		Details: "точка входа не найдена",
	}
}

// ManifestRule ищет файл сборки: go.mod, Makefile, CMakeLists.txt и подобные.
//
// Это предупреждение: одиночный исходник тоже может собираться.
type ManifestRule struct{}

// Name возвращает имя правила.
func (ManifestRule) Name() string { return "build-manifest" }

var manifestNames = []string{
	"go.mod", "makefile", "cmakelists.txt", "requirements.txt",
	"package.json", "cargo.toml", "pom.xml", "build.gradle",
}

// Check ищет манифест сборки.
func (ManifestRule) Check(file File) model.Check {
	if isArchive(file.Name) {
		entries, err := archiveEntries(file.Content)
		if err == nil {
			for _, entry := range entries {
				if isManifest(path.Base(entry.Name)) {
					return model.Check{
						Name:    "build-manifest",
						Status:  model.CheckPassed,
						Details: "манифест " + entry.Name,
					}
				}
			}
		}
	} else if isManifest(file.Name) {
		return model.Check{
			Name:    "build-manifest",
			Status:  model.CheckPassed,
			Details: "манифест " + file.Name,
		}
	}
	return model.Check{
		Name:    "build-manifest",
		Status:  model.CheckWarning,
		Details: "манифест сборки не найден",
	}
}

// hasEntryPoint ищет точку входа по расширению файла.
func hasEntryPoint(name string, content []byte) bool {
	switch extension(name) {
	case ".go":
		return bytes.Contains(content, []byte("package main")) &&
			bytes.Contains(content, []byte("func main("))
	case ".py":
		return bytes.Contains(content, []byte("if __name__"))
	case ".c", ".cpp", ".cc":
		return bytes.Contains(content, []byte("int main("))
	case ".java":
		return bytes.Contains(content, []byte("static void main("))
	case ".rs":
		return bytes.Contains(content, []byte("fn main("))
	case ".js", ".ts":
		return bytes.Contains(content, []byte("function main")) ||
			bytes.Contains(content, []byte("console.log"))
	}
	return false
}

// isManifest сообщает, похоже ли имя на файл сборки.
func isManifest(name string) bool {
	lower := strings.ToLower(name)
	for _, manifest := range manifestNames {
		if lower == manifest {
			return true
		}
	}
	return false
}

// knownFormat сообщает, известен ли формат файла.
func knownFormat(name string) bool {
	ext := extension(name)
	for _, known := range knownExtensions {
		if ext == known {
			return true
		}
	}
	return false
}

// extension возвращает расширение в нижнем регистре.
func extension(name string) string {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".tar.gz") {
		return ".tar.gz"
	}
	return path.Ext(lower)
}

// isArchive сообщает, умеет ли правило читать архив.
func isArchive(name string) bool {
	return extension(name) == ".zip"
}

// entry — файл внутри архива.
type entry struct {
	Name    string
	Content []byte
}

// archiveEntries читает текстовые файлы из zip.
//
// Ограничения защищают от архивов с тысячами файлов и огромными вложениями.
func archiveEntries(content []byte) ([]entry, error) {
	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, err
	}
	const (
		maxEntries = 200
		maxSize    = 1 << 20
	)
	entries := make([]entry, 0, len(reader.File))
	for index, file := range reader.File {
		if index >= maxEntries {
			break
		}
		if file.FileInfo().IsDir() {
			continue
		}
		if file.UncompressedSize64 > maxSize {
			entries = append(entries, entry{Name: file.Name})
			continue
		}
		opened, err := file.Open()
		if err != nil {
			continue
		}
		buffer := bytes.NewBuffer(make([]byte, 0, int(file.UncompressedSize64)))
		if _, err := buffer.ReadFrom(opened); err != nil {
			opened.Close()
			continue
		}
		opened.Close()
		entries = append(entries, entry{Name: file.Name, Content: buffer.Bytes()})
	}
	return entries, nil
}

// formatSize переводит байты в человекочитаемый вид.
func formatSize(size int64) string {
	const unit = 1024
	switch {
	case size < unit:
		return fmt.Sprintf("%d Б", size)
	case size < unit*unit:
		return fmt.Sprintf("%.1f КБ", float64(size)/unit)
	default:
		return fmt.Sprintf("%.1f МБ", float64(size)/(unit*unit))
	}
}
