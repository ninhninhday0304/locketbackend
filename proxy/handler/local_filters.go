package handler

// local_filters.go — bơm catalog khung (camera_filter_config bundled) vào mọi
// response /getFilters, để khung hiện trong app kể cả khi upstream trả list rỗng.
// Catalog + thumbnail đều self-host trên edge của B (/cdn/rc/...).

import (
	"encoding/json"
	"strings"
	"sync"
)

type localFilterSet struct {
	catalog []any
	ids     []string
	groups  []any
}

var (
	localFilterOnce sync.Once
	localFilters    *localFilterSet
)

func getLocalFilterSet() *localFilterSet {
	localFilterOnce.Do(func() {
		set := &localFilterSet{}
		var cfg map[string]any
		if err := json.Unmarshal([]byte(cameraFilterConfigJSON), &cfg); err != nil {
			localFilters = set
			return
		}
		if v, ok := cfg["remoteFilters"].([]any); ok {
			set.catalog = v
		}
		if v, ok := cfg["pickerFilters"].([]any); ok {
			for _, x := range v {
				if s, ok := x.(string); ok && s != "" {
					set.ids = append(set.ids, s)
				}
			}
		}
		if v, ok := cfg["filterGroups"].([]any); ok {
			set.groups = v
		}
		localFilters = set
	})
	return localFilters
}

func unionFiltersByID(base []any, extra []any) []any {
	seen := make(map[string]bool, len(base)+len(extra))
	out := make([]any, 0, len(base)+len(extra))
	add := func(items []any) {
		for _, it := range items {
			m, ok := it.(map[string]any)
			if !ok {
				continue
			}
			id, _ := m["id"].(string)
			if id == "" {
				if u, ok := m["uid"].(string); ok {
					id = u
				}
			}
			key := strings.ToLower(id)
			if key != "" && seen[key] {
				continue
			}
			if key != "" {
				seen[key] = true
			}
			out = append(out, it)
		}
	}
	add(base)
	add(extra)
	return out
}

func unionStringList(base []any, extra []string) []any {
	seen := make(map[string]bool, len(base)+len(extra))
	out := make([]any, 0, len(base)+len(extra))
	for _, it := range base {
		s, ok := it.(string)
		if !ok || s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	for _, s := range extra {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func mergeGroupsByID(base []any, extra []any) []any {
	out := make([]any, 0, len(base)+len(extra))
	index := make(map[string]int, len(base))
	for _, it := range base {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		id, _ := m["id"].(string)
		index[strings.ToLower(id)] = len(out)
		out = append(out, it)
	}
	for _, it := range extra {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		id, _ := m["id"].(string)
		if pos, ok := index[strings.ToLower(id)]; ok {
			if dst, ok := out[pos].(map[string]any); ok {
				if ids, ok := m["filterIds"].([]any); ok {
					dst["filterIds"] = unionStringList(toAnyList(dst["filterIds"]), toStrList(ids))
					dst["filter_ids"] = dst["filterIds"]
				}
			}
			continue
		}
		index[strings.ToLower(id)] = len(out)
		out = append(out, it)
	}
	return out
}

func toAnyList(v any) []any {
	if a, ok := v.([]any); ok {
		return a
	}
	return nil
}

func toStrList(v any) []string {
	a, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(a))
	for _, x := range a {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// findFilterConfigMap tìm map chứa danh sách filter (remoteFilters/filters/pickerFilters).
func findFilterConfigMap(node any, depth int) map[string]any {
	if depth > 4 {
		return nil
	}
	m, ok := node.(map[string]any)
	if !ok {
		if arr, ok := node.([]any); ok {
			for _, it := range arr {
				if r := findFilterConfigMap(it, depth+1); r != nil {
					return r
				}
			}
		}
		return nil
	}
	for _, k := range []string{"remoteFilters", "remote_filters", "filters", "pickerFilters", "picker_filters"} {
		if v, ok := m[k].([]any); ok && len(v) > 0 {
			return m
		}
	}
	for _, v := range m {
		if r := findFilterConfigMap(v, depth+1); r != nil {
			return r
		}
	}
	return nil
}

// MergeLocalFilters gộp catalog khung self-host vào body /getFilters.
func MergeLocalFilters(rawJSON string) string {
	set := getLocalFilterSet()
	if set == nil || len(set.catalog) == 0 {
		return rawJSON
	}
	var root any
	if err := json.Unmarshal([]byte(rawJSON), &root); err != nil || root == nil {
		return rawJSON
	}
	target := findFilterConfigMap(root, 0)
	if target == nil {
		if m, ok := root.(map[string]any); ok {
			target = m
		} else {
			return rawJSON
		}
	}
	for _, key := range []string{"remoteFilters", "remote_filters", "filters"} {
		if cur, ok := target[key].([]any); ok {
			target[key] = unionFiltersByID(cur, set.catalog)
		}
	}
	for _, key := range []string{"pickerFilters", "picker_filters"} {
		if cur, ok := target[key].([]any); ok {
			target[key] = unionStringList(cur, set.ids)
		}
	}
	for _, key := range []string{"filterGroups", "filter_groups", "sheetFilters", "sheet_filters"} {
		if cur, ok := target[key].([]any); ok {
			target[key] = mergeGroupsByID(cur, set.groups)
		}
	}
	out, err := json.Marshal(root)
	if err != nil {
		return rawJSON
	}
	return string(out)
}
