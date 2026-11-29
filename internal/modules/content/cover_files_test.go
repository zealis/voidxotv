package content

import (
	"reflect"
	"testing"
)

func TestReplacePosterEntriesCollectsOldCovers(t *testing.T) {
	files := []any{
		map[string]any{"key": "media/7/v1/cover-1280x720.webp"},
		map[string]any{"key": "media/7/v1/poster.webp"},
		map[string]any{"key": "media/7/v1/poster-123.png"},
		"malformed",
	}
	newEntry := map[string]any{"key": "media/7/v1/poster-456.webp"}
	kept, oldKeys := replacePosterEntries(files, newEntry)
	wantOld := []string{"media/7/v1/poster.webp", "media/7/v1/poster-123.png"}
	if !reflect.DeepEqual(oldKeys, wantOld) {
		t.Fatalf("old keys=%v, want %v", oldKeys, wantOld)
	}
	if len(kept) != 3 || !reflect.DeepEqual(kept[0], files[0]) || kept[1] != "malformed" || !reflect.DeepEqual(kept[2], newEntry) {
		t.Fatalf("unexpected kept entries: %#v", kept)
	}
}

func TestReplacePosterEntriesWithoutOldCover(t *testing.T) {
	files := []any{map[string]any{"key": "media/7/v1/cover-1280x720.webp"}}
	newEntry := map[string]any{"key": "media/7/v1/poster-456.webp"}
	kept, oldKeys := replacePosterEntries(files, newEntry)
	if len(oldKeys) != 0 || len(kept) != 2 {
		t.Fatalf("kept=%v old=%v", kept, oldKeys)
	}
}
