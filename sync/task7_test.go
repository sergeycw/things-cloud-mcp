package sync

import (
	"encoding/json"
	"path/filepath"
	"testing"

	things "github.com/arthursoares/things-cloud-sdk"
)

// Task7 is what newer Things apps write. A Task6 task modified by a Task7
// item must take the new state, and a Task7 create must make a task.
func TestTask7ItemsApply(t *testing.T) {
	t.Parallel()
	syncer, err := Open(filepath.Join(t.TempDir(), "test.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer syncer.Close()

	mk := func(uuid string, kind things.ItemKind, action things.ItemAction, p map[string]any) things.Item {
		bs, _ := json.Marshal(p)
		return things.Item{UUID: uuid, Kind: kind, Action: action, P: bs}
	}
	items := []things.Item{
		mk("old", things.ItemKindTask, things.ItemActionCreated, map[string]any{"tt": "Old task", "tp": 0}),
		mk("old", things.ItemKindTask7, things.ItemActionModified, map[string]any{"tt": "Renamed in Task7", "ss": 3}),
		mk("new", things.ItemKindTask7, things.ItemActionCreated, map[string]any{"tt": "New in Task7", "tp": 1}),
	}
	if _, err := syncer.processItems(items, 0); err != nil {
		t.Fatal(err)
	}

	old, err := syncer.State().Task("old")
	if err != nil || old == nil {
		t.Fatalf("old task: %v %v", old, err)
	}
	if old.Title != "Renamed in Task7" || old.Status != things.TaskStatusCompleted {
		t.Errorf("old task not updated by Task7: title=%q status=%v", old.Title, old.Status)
	}
	created, err := syncer.State().Task("new")
	if err != nil || created == nil {
		t.Fatalf("Task7 create not applied: %v %v", created, err)
	}
	if created.Title != "New in Task7" || created.Type != things.TaskTypeProject {
		t.Errorf("Task7 create: title=%q type=%v", created.Title, created.Type)
	}
}
