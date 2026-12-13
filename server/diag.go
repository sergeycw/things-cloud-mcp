package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	thingscloud "github.com/arthursoares/things-cloud-sdk"
	"github.com/arthursoares/things-cloud-sdk/sync"
	"github.com/mark3labs/mcp-go/mcp"
)

// mcpSyncDiagnostics reports how the local mirror relates to Things Cloud,
// without any task content: history keys and indexes, a raw count of history
// items by entity kind and action, and the counts in the local mirror.
//
// Added after the first remote deploy: the mirror held ~235 tasks (103 with
// an empty title) while the Mac app held ~5800, and nothing in the logs said
// which history items the sync engine skipped.
func mcpSyncDiagnostics(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if uuid := req.GetString("uuid", ""); uuid != "" {
		return itemTrail(uuid)
	}
	out := map[string]any{}

	if history != nil {
		out["write_history_id"] = history.ID
		out["write_history_latest_server_index"] = history.LatestServerIndex
	}
	out["mirror_last_synced_index"] = syncer.LastSyncedIndex()

	if hs, err := client.Histories(); err != nil {
		out["own_history_keys_error"] = err.Error()
	} else {
		keys := make([]map[string]any, 0, len(hs))
		for _, h := range hs {
			entry := map[string]any{"id": h.ID}
			if full, err := client.History(h.ID); err != nil {
				entry["error"] = err.Error()
			} else {
				entry["latest_server_index"] = full.LatestServerIndex
				entry["schema"] = full.LatestSchemaVersion
			}
			keys = append(keys, entry)
		}
		out["own_history_keys"] = keys
	}

	// Raw scan of the write history, on a separate History value so the
	// indexes of the global one (used for commits) do not move.
	if history != nil {
		scan := client.HistoryWithID(history.ID)
		kinds := map[string]int{}
		taskFields := map[string]int{}
		uuids := map[string]map[string]bool{}
		pages, items, start := 0, 0, 0
		var scanErr error
		for {
			page, more, err := scan.Items(thingscloud.ItemsOptions{StartIndex: start})
			if err != nil {
				scanErr = err
				break
			}
			pages++
			for _, it := range page {
				items++
				k := fmt.Sprintf("%s/%s", it.Kind, it.Action)
				kinds[k]++
				if uuids[string(it.Kind)] == nil {
					uuids[string(it.Kind)] = map[string]bool{}
				}
				uuids[string(it.Kind)][it.UUID] = true
				// Payload field names (no values) per task kind, to compare
				// the Task6 and Task7 wire formats.
				if it.Kind == thingscloud.ItemKindTask || it.Kind == thingscloud.ItemKindTask7 {
					var fields map[string]json.RawMessage
					if json.Unmarshal(it.P, &fields) == nil {
						for f := range fields {
							taskFields[string(it.Kind)+"."+f]++
						}
					}
				}
			}
			if !more || len(page) == 0 || scan.LoadedServerIndex <= start {
				break
			}
			start = scan.LoadedServerIndex
		}
		distinct := map[string]int{}
		for k, set := range uuids {
			distinct[k] = len(set)
		}
		raw := map[string]any{
			"pages":                  pages,
			"items":                  items,
			"end_index":              scan.LoadedServerIndex,
			"latest_server_index":    scan.LatestServerIndex,
			"by_kind_action":         sortedCounts(kinds),
			"distinct_uuids_by_kind": distinct,
			"task_payload_fields":    sortedCounts(taskFields),
		}
		if scanErr != nil {
			raw["error"] = scanErr.Error()
		}
		out["raw_scan"] = raw
	}

	state := syncer.State()
	mirror := map[string]any{}
	if tasks, err := state.AllTasks(sync.QueryOpts{IncludeCompleted: true, IncludeTrashed: true}); err == nil {
		empty := 0
		for _, t := range tasks {
			if t.Title == "" {
				empty++
			}
		}
		mirror["tasks"] = len(tasks)
		mirror["tasks_empty_title"] = empty
	} else {
		mirror["tasks_error"] = err.Error()
	}
	if changes, err := syncer.ChangesSinceIndex(-1); err == nil {
		byType := map[string]int{}
		for _, c := range changes {
			key := c.ChangeType()
			if u, ok := c.(interface{ EntityType() string }); ok && key == "UnknownChange" {
				key += ":" + u.EntityType()
			}
			byType[key]++
		}
		mirror["change_log"] = sortedCounts(byType)
	}
	out["mirror"] = mirror

	bs, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(string(bs)), nil
}

func sortedCounts(m map[string]int) []map[string]any {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	res := make([]map[string]any, 0, len(keys))
	for _, k := range keys {
		res = append(res, map[string]any{"key": k, "count": m[k]})
	}
	return res
}

// itemTrail lists every history item of one entity: index, kind, action,
// payload field names, and the values of the state fields only (status,
// stop date, trash, schedule). Titles and notes stay out.
func itemTrail(uuid string) (*mcp.CallToolResult, error) {
	if history == nil {
		return mcp.NewToolResultError("history not ready"), nil
	}
	stateFields := []string{"ss", "sp", "tr", "st", "sr", "tir", "tp"}
	scan := client.HistoryWithID(history.ID)
	var trail []map[string]any
	start := 0
	for {
		page, more, err := scan.Items(thingscloud.ItemsOptions{StartIndex: start})
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		for _, it := range page {
			if it.UUID != uuid {
				continue
			}
			entry := map[string]any{"kind": it.Kind, "action": it.Action.String()}
			if it.ServerIndex != nil {
				entry["index"] = *it.ServerIndex
			}
			var fields map[string]json.RawMessage
			if json.Unmarshal(it.P, &fields) == nil {
				names := make([]string, 0, len(fields))
				for f := range fields {
					names = append(names, f)
				}
				sort.Strings(names)
				entry["fields"] = names
				for _, f := range stateFields {
					if v, ok := fields[f]; ok {
						entry[f] = v
					}
				}
			}
			trail = append(trail, entry)
		}
		if !more || len(page) == 0 || scan.LoadedServerIndex <= start {
			break
		}
		start = scan.LoadedServerIndex
	}
	bs, err := json.MarshalIndent(map[string]any{"uuid": uuid, "items": trail}, "", "  ")
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(string(bs)), nil
}
