package builds_test

import (
	"testing"

	"github.com/Polsky75/vyshbuild/internal/builds"
	"github.com/Polsky75/vyshbuild/internal/model"
)

func TestListByAssignmentKeepsCreationOrder(t *testing.T) {
	reports := builds.NewMemoryReports()
	seed := []model.BuildReport{
		{ID: "r1", AssignmentID: "hw-1", Student: "ivanov", Status: model.BuildPassed},
		{ID: "r2", AssignmentID: "hw-2", Student: "petrov", Status: model.BuildFailed},
		{ID: "r3", AssignmentID: "hw-1", Student: "sidorov", Status: model.BuildFailed},
	}
	for _, report := range seed {
		if err := reports.Save(report); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}

	got := reports.ListByAssignment("hw-1")
	if len(got) != 2 {
		t.Fatalf("отчётов %d, ожидалось 2", len(got))
	}
	if got[0].ID != "r1" || got[1].ID != "r3" {
		t.Errorf("порядок = %q, %q; ожидался r1, r3", got[0].ID, got[1].ID)
	}
}

func TestListByAssignmentReturnsEmptySlice(t *testing.T) {
	reports := builds.NewMemoryReports()

	got := reports.ListByAssignment("hw-1")
	if got == nil {
		t.Fatal("результат nil, ожидался пустой срез")
	}
	if len(got) != 0 {
		t.Errorf("отчётов %d, ожидалось 0", len(got))
	}
}
