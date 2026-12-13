package sync

import (
	"path/filepath"
	"testing"
	"time"

	things "github.com/arthursoares/things-cloud-sdk"
)

// TestTasksOfHiddenParentsExcluded covers open tasks under a trashed or a
// closed project, directly or through a heading. The Things app does not show
// them in any list, so the server must not return them either.
func TestTasksOfHiddenParentsExcluded(t *testing.T) {
	t.Parallel()
	syncer, err := Open(filepath.Join(t.TempDir(), "test.db"), nil)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer syncer.Close()

	now := time.Now().UTC()
	yesterday := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC).Add(-24 * time.Hour)

	project := func(uuid string, status things.TaskStatus, trash bool) {
		syncer.saveTask(&things.Task{UUID: uuid, Title: uuid, Type: things.TaskTypeProject, Status: status, InTrash: trash, Schedule: things.TaskScheduleAnytime})
	}
	project("p-live", things.TaskStatusPending, false)
	project("p-trashed", things.TaskStatusPending, true)
	project("p-done", things.TaskStatusCompleted, false)
	syncer.saveTask(&things.Task{UUID: "h-in-trashed", Title: "heading", Type: things.TaskTypeHeading, ParentTaskIDs: []string{"p-trashed"}})

	task := func(uuid, project, heading string) {
		tk := &things.Task{UUID: uuid, Title: uuid, Status: things.TaskStatusPending, Schedule: things.TaskScheduleAnytime, ScheduledDate: &yesterday}
		if project != "" {
			tk.ParentTaskIDs = []string{project}
		}
		if heading != "" {
			tk.ActionGroupIDs = []string{heading}
		}
		syncer.saveTask(tk)
	}
	task("t-loose", "", "")
	task("t-live", "p-live", "")
	task("t-trashed-project", "p-trashed", "")
	task("t-done-project", "p-done", "")
	task("t-trashed-heading", "", "h-in-trashed")

	want := map[string]bool{"t-loose": true, "t-live": true}
	lists := map[string]func(QueryOpts) ([]*things.Task, error){
		"AllTasks":     syncer.State().AllTasks,
		"TasksInToday": syncer.State().TasksInToday,
	}
	for name, list := range lists {
		tasks, err := list(QueryOpts{})
		if err != nil {
			t.Fatalf("%s failed: %v", name, err)
		}
		got := map[string]bool{}
		for _, tk := range tasks {
			got[tk.UUID] = true
		}
		for uuid := range want {
			if !got[uuid] {
				t.Errorf("%s: missing %s", name, uuid)
			}
		}
		for uuid := range got {
			if !want[uuid] {
				t.Errorf("%s: unexpected %s", name, uuid)
			}
		}
	}

	// With completed items included, a task of a closed project comes back,
	// but a task of a trashed project still does not.
	tasks, err := syncer.State().AllTasks(QueryOpts{IncludeCompleted: true})
	if err != nil {
		t.Fatalf("AllTasks failed: %v", err)
	}
	got := map[string]bool{}
	for _, tk := range tasks {
		got[tk.UUID] = true
	}
	if !got["t-done-project"] || got["t-trashed-project"] {
		t.Errorf("IncludeCompleted: got %v", got)
	}
}
