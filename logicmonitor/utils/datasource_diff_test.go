package utils

import (
	"reflect"
	"testing"

	"terraform-provider-logicmonitor/models"
)

func TestOrderDataPointsLike(t *testing.T) {
	var in []*models.DataPoint
	for _, n := range []string{"a", "x", "c", "y"} {
		n := n
		in = append(in, &models.DataPoint{Name: &n})
	}
	prior := []interface{}{map[string]interface{}{"name": "c"}, map[string]interface{}{"name": "a"}}
	var got []string
	for _, dp := range OrderDataPointsLike(in, prior) {
		got = append(got, *dp.Name)
	}
	if want := []string{"c", "a", "x", "y"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSuppressEquivalentTagList(t *testing.T) {
	if !SuppressEquivalentTagList("", "a,b,c", "c,a,b", nil) || SuppressEquivalentTagList("", "a,b", "a,c", nil) {
		t.Error("tag order should be ignored, tag content not")
	}
}
