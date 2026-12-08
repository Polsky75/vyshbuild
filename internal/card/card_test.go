package card_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Polsky75/vyshbuild/internal/card"
	"github.com/Polsky75/vyshbuild/internal/model"
)

func TestWriteShowsPassedReport(t *testing.T) {
	report := model.BuildReport{
		ID:           "r1",
		Student:      "Иван Иванов",
		AssignmentID: "hw-1",
		Status:       model.BuildPassed,
		Score:        0.88,
		CreatedAt:    time.Date(2026, 12, 7, 20, 15, 0, 0, time.UTC),
		Checks: []model.Check{
			{Name: "file-size", Status: model.CheckPassed, Details: "размер 29 Б"},
			{Name: "build-manifest", Status: model.CheckWarning, Details: "манифест не найден"},
		},
		Artifact: model.Artifact{
			Name:   "main.go",
			Size:   29,
			SHA256: "55a60bb97151b2b4b680462447ce60ec34511b14fa10d77440c97b9777101566",
		},
	}

	var out strings.Builder
	if err := card.Write(&out, report); err != nil {
		t.Fatalf("Write: %v", err)
	}
	page := out.String()

	for _, want := range []string{
		"Собран", "Иван Иванов", "hw-1", "88", "file-size",
		"предупреждение", "main.go", "55a60bb97151", "07.12.2026 20:15",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("на карточке нет %q", want)
		}
	}
}

func TestWriteShowsFailedReport(t *testing.T) {
	report := model.BuildReport{
		ID:      "r2",
		Student: "Пётр Петров",
		Status:  model.BuildFailed,
		Score:   0.25,
		Checks: []model.Check{
			{Name: "entry-point", Status: model.CheckFailed, Details: "нет точки входа"},
		},
	}

	var out strings.Builder
	if err := card.Write(&out, report); err != nil {
		t.Fatalf("Write: %v", err)
	}
	page := out.String()

	if !strings.Contains(page, "Не собран") {
		t.Error("нет метки «Не собран»")
	}
	if !strings.Contains(page, `class="head failed"`) {
		t.Error("нет красной шапки")
	}
	if !strings.Contains(page, "провалено") {
		t.Error("нет метки проверки «провалено»")
	}
}

func TestWriteEscapesStudentName(t *testing.T) {
	report := model.BuildReport{
		Student: `<script>alert(1)</script>`,
		Status:  model.BuildPassed,
	}

	var out strings.Builder
	if err := card.Write(&out, report); err != nil {
		t.Fatalf("Write: %v", err)
	}
	page := out.String()

	if strings.Contains(page, "<script>alert(1)</script>") {
		t.Error("имя студента не экранировано")
	}
	if !strings.Contains(page, "&lt;script&gt;") {
		t.Error("нет экранированного имени")
	}
}
