package resources

import "testing"

func TestPropertysource(t *testing.T) {
	if err := Propertysource().InternalValidate(nil, true); err != nil {
		t.Fatal(err)
	}
	if sortedTags("terraform, test") != sortedTags("test,terraform") {
		t.Error("tags in another order must not be a diff")
	}
	if sortedTags("a,b") == sortedTags("a,c") {
		t.Error("different tags must be a diff")
	}
}
