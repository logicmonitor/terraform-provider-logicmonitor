package utils

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"terraform-provider-logicmonitor/models"
)

// A datasource update is a PUT of the whole module. Two things in it destroy data unless handled:
//   - a datapoint sent without its id is deleted and re-created by LogicMonitor, which drops its history;
//   - a field the provider does not model is simply not sent, so LogicMonitor clears it (issue #172: an imported
//     script DataSource lost its groovyScript and the plan showed nothing).
// KeepDataPointIDs and DatasourceUnmodeledFields work on the module as currently stored (a raw GET).

// KeepDataPointIDs gives every planned datapoint the id (and Exchange originId) of the stored datapoint with the same
// name. Matching by name, not list position, so reordering or inserting datapoints in config never moves history
// from one datapoint to another. New names get no id and are created.
func KeepDataPointIDs(planned []*models.DataPoint, current map[string]interface{}) {
	byName := map[string]map[string]interface{}{}
	dps, _ := current["dataPoints"].([]interface{})
	for _, v := range dps {
		if dp, ok := v.(map[string]interface{}); ok {
			if name, ok := dp["name"].(string); ok {
				byName[name] = dp
			}
		}
	}
	for _, dp := range planned {
		if dp == nil || dp.Name == nil {
			continue
		}
		if cur, ok := byName[*dp.Name]; ok {
			if id, ok := cur["id"].(float64); ok {
				dp.ID = int32(id)
			}
			if origin, ok := cur["originId"].(string); ok {
				dp.OriginID = origin
			}
		}
	}
}

// DatasourceUnmodeledFields lists the stored values an update would erase: masked collectorAttribute secrets, keys of the Active Discovery config and method, and the datapoints that carry a value but have no field in
// the provider's models. Empty means the PUT is lossless.
func DatasourceUnmodeledFields(current map[string]interface{}) []string {
	var lost []string
	add := func(prefix string, raw interface{}, model interface{}, ignore ...string) {
		obj, ok := raw.(map[string]interface{})
		if !ok {
			return
		}
		for _, k := range unmodeledKeys(obj, model, ignore...) {
			lost = append(lost, prefix+"."+k)
		}
	}
	// Unmodeled collectorAttribute fields round-trip through collector_attribute_extras, except secrets: the API
	// returns them masked, and sending the mask back would overwrite the real value (jdbc password).
	if ca, ok := current["collectorAttribute"].(map[string]interface{}); ok {
		var masked []string
		for k, v := range ca {
			if v == "********" {
				masked = append(masked, k)
			}
		}
		sort.Strings(masked)
		for _, k := range masked {
			lost = append(lost, fmt.Sprintf("collectorAttribute(%v).%s", ca["name"], k))
		}
	}
	if ad, ok := current["autoDiscoveryConfig"].(map[string]interface{}); ok {
		add("autoDiscoveryConfig", ad, models.AutoDiscoveryConfiguration{}, "method")
		if m, ok := ad["method"].(map[string]interface{}); ok {
			add(fmt.Sprintf("autoDiscoveryConfig.method(%v)", m["name"]), m, models.AutoDiscoveryMethod{})
		}
		filters, _ := ad["filters"].([]interface{})
		for i, f := range filters {
			add(fmt.Sprintf("autoDiscoveryConfig.filters[%d]", i), f, models.AutoDiscoveryFilter{})
		}
	}
	if eri, ok := current["eriDiscoveryConfig"].(map[string]interface{}); ok {
		add(fmt.Sprintf("eriDiscoveryConfig(%v)", eri["name"]), eri, models.ScriptERIDiscoveryAttributeV2{})
	}
	dps, _ := current["dataPoints"].([]interface{})
	for _, v := range dps {
		if dp, ok := v.(map[string]interface{}); ok {
			add(fmt.Sprintf("dataPoints[%v]", dp["name"]), dp, models.DataPoint{}, "dataSourceId")
			names, _ := dp["statusDisplayNames"].([]interface{})
			for i, sdn := range names { // id and datapointId are assigned by LogicMonitor
				add(fmt.Sprintf("dataPoints[%v].statusDisplayNames[%d]", dp["name"], i), sdn, models.DataPointStatusDisplayName{}, "id", "datapointId")
			}
		}
	}
	return lost
}

// DatasourceUpdateRefusal returns the error to refuse an update with, or nil when the update is lossless.
func DatasourceUpdateRefusal(id interface{}, current map[string]interface{}) error {
	if lost := DatasourceUnmodeledFields(current); len(lost) > 0 {
		return fmt.Errorf("refusing to update datasource %v: it has values this provider cannot represent, and the update would erase them: %s",
			id, strings.Join(lost, ", "))
	}
	return nil
}

// unmodeledKeys returns the keys of raw that hold a non-empty value and are not a json field of model (a struct).
func unmodeledKeys(raw map[string]interface{}, model interface{}, ignore ...string) []string {
	known := map[string]bool{}
	for _, k := range ignore {
		known[k] = true
	}
	t := reflect.TypeOf(model)
	for i := 0; i < t.NumField(); i++ {
		known[strings.Split(t.Field(i).Tag.Get("json"), ",")[0]] = true
	}
	var out []string
	for k, v := range raw {
		if !known[k] && !isEmptyJSON(v) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func isEmptyJSON(v interface{}) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case bool:
		return !x
	case float64:
		return x == 0
	case []interface{}:
		return len(x) == 0
	case map[string]interface{}:
		return len(x) == 0
	}
	return false
}
