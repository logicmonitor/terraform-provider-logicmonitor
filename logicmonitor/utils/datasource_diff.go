package utils

import (
	"sort"
	"strings"

	"terraform-provider-logicmonitor/models"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// SuppressEquivalentTagList ignores the order of a comma separated tag list; LogicMonitor does not keep it.
func SuppressEquivalentTagList(_ string, oldValue, newValue string, _ *schema.ResourceData) bool {
	a, b := strings.Split(oldValue, ","), strings.Split(newValue, ",")
	sort.Strings(a)
	sort.Strings(b)
	return strings.Join(a, ",") == strings.Join(b, ",")
}

// OrderDataPointsLike returns dps in the order their names have in prior (the data_points list in state or config),
// followed by any not in prior. LogicMonitor returns datapoints in its own order; without this a config listing
// them differently would show a diff forever.
func OrderDataPointsLike(dps []*models.DataPoint, prior interface{}) []*models.DataPoint {
	rank := map[string]int{}
	list, _ := prior.([]interface{})
	for i, v := range list {
		if m, ok := v.(map[string]interface{}); ok {
			if name, ok := m["name"].(string); ok {
				rank[name] = i + 1
			}
		}
	}
	out := append([]*models.DataPoint(nil), dps...)
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := rank[name(out[i])], rank[name(out[j])]
		if ri == 0 || rj == 0 {
			return ri != 0 && rj == 0 // known before unknown, unknown keep server order
		}
		return ri < rj
	})
	return out
}

func name(dp *models.DataPoint) string {
	if dp == nil || dp.Name == nil {
		return ""
	}
	return *dp.Name
}
