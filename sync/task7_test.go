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

// Orphan changes and legacy UUIDs do not make entities: the Things app has
// neither (see isLegacyUUID).
func TestOrphanAndLegacyItemsSkipped(t *testing.T) {
	t.Parallel()
	syncer, err := Open(filepath.Join(t.TempDir(), "test.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer syncer.Close()

	mk := func(uuid string, action things.ItemAction, p map[string]any) things.Item {
		bs, _ := json.Marshal(p)
		return things.Item{UUID: uuid, Kind: things.ItemKindTask, Action: action, P: bs}
	}
	items := []things.Item{
		mk("orphanShortId12345678", things.ItemActionModified, map[string]any{"rt": []string{}}),
		mk("116CAFF3-77AE-452E-AA26-FB2F093EA44C", things.ItemActionCreated, map[string]any{"tt": "Legacy", "tp": 0}),
		mk("2621D151-45E1-4BFC-9055-4961D49BA2C3-20181107", things.ItemActionCreated, map[string]any{"tt": "Legacy repeat", "tp": 0}),
		mk("CC-Things-Todo-Welcome", things.ItemActionCreated, map[string]any{"tt": "Onboarding", "tp": 0}),
		mk("normalShortId123456789", things.ItemActionCreated, map[string]any{"tt": "Normal", "tp": 0}),
		mk("normalShortId123456789", things.ItemActionModified, map[string]any{"ss": 3}),
	}
	if _, err := syncer.processItems(items, 0); err != nil {
		t.Fatal(err)
	}
	for _, uuid := range []string{"CC-Things-Todo-Welcome", "orphanShortId12345678", "116CAFF3-77AE-452E-AA26-FB2F093EA44C", "2621D151-45E1-4BFC-9055-4961D49BA2C3-20181107"} {
		if task, _ := syncer.State().Task(uuid); task != nil {
			t.Errorf("%s: expected no task, got %+v", uuid, task)
		}
	}
	normal, err := syncer.State().Task("normalShortId123456789")
	if err != nil || normal == nil || normal.Status != things.TaskStatusCompleted {
		t.Errorf("normal task: %+v %v", normal, err)
	}
}

// A repeat rule ("rr") marks a template; an explicit null clears it.
func TestRepeatTemplateFlag(t *testing.T) {
	t.Parallel()
	syncer, err := Open(filepath.Join(t.TempDir(), "test.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer syncer.Close()

	mk := func(action things.ItemAction, p string) things.Item {
		return things.Item{UUID: "tmplShortId1234567890", Kind: things.ItemKindTask7, Action: action, P: json.RawMessage(p)}
	}
	check := func(want bool) {
		t.Helper()
		task, err := syncer.State().Task("tmplShortId1234567890")
		if err != nil || task == nil {
			t.Fatalf("task: %v %v", task, err)
		}
		if task.RepeatTemplate != want {
			t.Errorf("RepeatTemplate = %v, want %v", task.RepeatTemplate, want)
		}
	}
	if _, err := syncer.processItems([]things.Item{mk(things.ItemActionCreated, `{"tt":"Pay taxes","tp":0,"st":2,"rr":{"tp":0,"fu":256,"fa":1,"of":[{"dy":18}]}}`)}, 0); err != nil {
		t.Fatal(err)
	}
	check(true)
	if _, err := syncer.processItems([]things.Item{mk(things.ItemActionModified, `{"tt":"Pay taxes!"}`)}, 1); err != nil {
		t.Fatal(err)
	}
	check(true)
	if _, err := syncer.processItems([]things.Item{mk(things.ItemActionModified, `{"rr":null}`)}, 2); err != nil {
		t.Fatal(err)
	}
	check(false)
}
