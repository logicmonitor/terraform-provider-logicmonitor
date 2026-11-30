package utils

import (
	"encoding/json"
	"reflect"
	"testing"

	"terraform-provider-logicmonitor/models"
)

func raw(t *testing.T, s string) map[string]interface{} {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestDatasourceUnmodeledFields(t *testing.T) {
	// only modeled fields: nothing would be lost
	ok := raw(t, `{"collectorAttribute":{"name":"script"},"autoDiscoveryConfig":{"deleteInactiveInstance":true,"filters":[],"method":{"name":"ad_script"}},
		"dataPoints":[{"id":1,"dataSourceId":9,"name":"a","alertExpr":"> 1","originId":"o"}]}`)
	if lost := DatasourceUnmodeledFields(ok); len(lost) != 0 {
		t.Errorf("unexpected %v", lost)
	}
	// values the models do not have must be reported, empty ones ignored
	// jdbc's password is masked by the API and ad_paasjsonpath is rare: neither is modeled by any PR
	wmi := raw(t, `{"collectorAttribute":{"name":"jdbc","username":"u","password":"********","query":""},
		"autoDiscoveryConfig":{"method":{"name":"ad_paasjsonpath","instancePath":"$.results[*]"},
			"filters":[{"attribute":"a","operation":"Equal","value":"x","comment":""},{"attribute":"b","operation":"Equal","newKey":"y"}]},
		"eriDiscoveryConfig":{"name":"ad_script","groovyScript":"return 0","newEriField":"z"},
		"dataPoints":[{"name":"a","someNewField":"x"}]}`)
	// collectorAttribute fields round-trip through collector_attribute_extras; only the masked password is lost
	want := []string{"collectorAttribute(jdbc).password",
		"autoDiscoveryConfig.method(ad_paasjsonpath).instancePath", "autoDiscoveryConfig.filters[1].newKey",
		"eriDiscoveryConfig(ad_script).newEriField", "dataPoints[a].someNewField"}
	if lost := DatasourceUnmodeledFields(wmi); !reflect.DeepEqual(lost, want) {
		t.Errorf("got %v, want %v", lost, want)
	}
	if DatasourceUpdateRefusal(7, ok) != nil || DatasourceUpdateRefusal(7, wmi) == nil {
		t.Error("refusal must follow DatasourceUnmodeledFields")
	}
}

func dps(names ...string) []*models.DataPoint {
	var out []*models.DataPoint
	for _, n := range names {
		n := n
		out = append(out, &models.DataPoint{Name: &n})
	}
	return out
}

func TestKeepDataPointIDsMatchesByName(t *testing.T) {
	current := raw(t, `{"dataPoints":[{"id":10,"name":"a","originId":"oa"},{"id":11,"name":"b"}]}`)
	planned := dps("new", "b", "a") // reordered, one added in front
	KeepDataPointIDs(planned, current)
	got := []int32{planned[0].ID, planned[1].ID, planned[2].ID}
	if !reflect.DeepEqual(got, []int32{0, 11, 10}) || planned[2].OriginID != "oa" {
		t.Errorf("ids %v origin %q", got, planned[2].OriginID)
	}
}

func TestDatasourceUnmodeledFieldsStatusDisplayNames(t *testing.T) {
	m := raw(t, `{"collectorAttribute":{"name":"openmetrics","url":"http://x"},"dataPoints":[{"name":"a","userParam1":"m",
		"statusDisplayNames":[{"id":1,"datapointId":2,"statusDisplayName":"up","operator":"EQ","metricValue":"1"},
		                      {"id":3,"datapointId":2,"statusDisplayName":"down","operator":"EQ","metricValue":"0","color":"red"}]}]}`)
	want := []string{"dataPoints[a].statusDisplayNames[1].color"}
	if lost := DatasourceUnmodeledFields(m); !reflect.DeepEqual(lost, want) {
		t.Errorf("got %v, want %v", lost, want)
	}
}
