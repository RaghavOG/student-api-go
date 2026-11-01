package idgen_test

import (
	"regexp"
	"testing"

	"student-api/pkg/idgen"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestNewUUID(t *testing.T) {
	seen := make(map[string]bool)
	const count = 1000

	for i := 0; i < count; i++ {
		id := idgen.NewUUID()
		if !uuidRegex.MatchString(id) {
			t.Fatalf("generated invalid UUID format: %q", id)
		}
		if seen[id] {
			t.Fatalf("collision detected for UUID: %s", id)
		}
		seen[id] = true
	}
}
