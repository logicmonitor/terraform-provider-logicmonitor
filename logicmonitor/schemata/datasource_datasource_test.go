package schemata

import (
	"reflect"
	"testing"

	"terraform-provider-logicmonitor/models"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The logicmonitor_datasource data source must keep access_group_ids (d.Set failed silently while it was a TypeInt).
func TestDataSourceDatasourceAccessGroupIDs(t *testing.T) {
	name, interval, method := "m", int32(60), "script"
	d := schema.TestResourceDataRaw(t, DataSourceDatasourceSchema(), map[string]interface{}{})
	SetDatasourceResourceData(d, &models.Datasource{Name: &name, CollectInterval: &interval, CollectMethod: &method,
		CollectorAttribute: &models.CollectorAttribute{Name: &method}, AccessGroupIds: []int32{1, 7}})
	if got := d.Get("access_group_ids"); !reflect.DeepEqual(got, []interface{}{1, 7}) {
		t.Errorf("access_group_ids = %v, want [1 7]", got)
	}
}
