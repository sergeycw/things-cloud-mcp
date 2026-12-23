package sync

import (
	"path/filepath"
	"testing"

	things "github.com/arthursoares/things-cloud-sdk"
)

// TestProjectTasksUnderHeadings covers the way Things Cloud stores a task
// under a heading: the heading in "agr" and no project. The project list must
// still return it, after the tasks without a heading.
func TestProjectTasksUnderHeadings(t *testing.T) {
	t.Parallel()
	syncer, err := Open(filepath.Join(t.TempDir(), "test.db"), nil)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer syncer.Close()

	syncer.saveTask(&things.Task{UUID: "p", Title: "p", Type: things.TaskTypeProject, Schedule: things.TaskScheduleAnytime})
	syncer.saveTask(&things.Task{UUID: "h-main", Title: "Main flow", Type: things.TaskTypeHeading, ParentTaskIDs: []string{"p"}, Index: 1})
	syncer.saveTask(&things.Task{UUID: "h-backlog", Title: "Backlog", Type: things.TaskTypeHeading, ParentTaskIDs: []string{"p"}, Index: 2})
	syncer.saveTask(&things.Task{UUID: "h-trashed", Title: "Old", Type: things.TaskTypeHeading, ParentTaskIDs: []string{"p"}, InTrash: true, Index: 3})
	syncer.saveTask(&things.Task{UUID: "h-other", Title: "Backlog", Type: things.TaskTypeHeading, ParentTaskIDs: []string{"other"}})

	task := func(uuid, project, heading string, index int) {
		tk := &things.Task{UUID: uuid, Title: uuid, Schedule: things.TaskScheduleAnytime, Index: index}
		if project != "" {
			tk.ParentTaskIDs = []string{project}
		}
		if heading != "" {
			tk.ActionGroupIDs = []string{heading}
		}
		syncer.saveTask(tk)
	}
	task("t-backlog", "", "h-backlog", 0)
	task("t-main", "", "h-main", 0)
	task("t-loose", "p", "", 5)
	task("t-trashed-heading", "", "h-trashed", 0)
	task("t-other", "", "h-other", 0)

	tasks, err := syncer.State().TasksInProject("p", QueryOpts{})
	if err != nil {
		t.Fatalf("TasksInProject failed: %v", err)
	}
	var got []string
	for _, tk := range tasks {
		got = append(got, tk.UUID)
	}
	want := []string{"t-loose", "t-main", "t-backlog"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}

	for title, want := range map[string]string{"backlog": "h-backlog", "Main flow": "h-main", "Old": "", "Later": ""} {
		uuid, err := syncer.State().HeadingInProject("p", title)
		if err != nil {
			t.Fatalf("HeadingInProject(%q) failed: %v", title, err)
		}
		if uuid != want {
			t.Fatalf("HeadingInProject(%q) = %q, want %q", title, uuid, want)
		}
	}
}
