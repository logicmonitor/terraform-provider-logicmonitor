package schemata

import (
	"reflect"
	"testing"

	"terraform-provider-logicmonitor/models"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func str(s string) *string { return &s }

// Every field of the polymorphic collector attribute and discovery method, and of the datapoints, must survive
// API model -> Terraform state -> API model; a field lost here is a field erased by the next update.
func TestDatasourceFieldsRoundTrip(t *testing.T) {
	ca := &models.CollectorAttribute{Name: str("openmetrics"), URL: "http://h:9100/metrics", Headers: "X: 1", ConnectTimeout: 2000,
		ReadTimeout: 10000, FollowRedirect: true, GroovyScript: "return 0", ScriptType: "embed", LinuxCmdline: "lc", LinuxScript: "ls",
		WindowsCmdline: "wc", WindowsScript: "ws", IP: "##HOSTNAME##", Port: "443", Request: "GET / HTTP/1.1", UseSSL: true}
	method := &models.AutoDiscoveryMethod{Name: str("ad_openmetrics"), URL: "http://h:9100/metrics", Headers: "X: 1", ConnectTimeout: 2000,
		ReadTimeout: 10000, FollowRedirect: true, MetricName: "node_cpu_seconds_total.*", InstanceLabel: "cpu", InstancePropertyTags: "cpu",
		GroupLabel: "None", GroovyScript: "return 0", Type: "embeded", LinuxCmdline: "lc", LinuxScript: "ls", WinCmdline: "wc", WinScript: "ws"}
	dp := &models.DataPoint{Name: str("idle"), UserParam1: "node_cpu_seconds_total", UserParam2: `mode="idle"`, UserParam3: "none",
		AdAdvSettingEnabled: true, WarnAdAdvSetting: "w", ErrorAdAdvSetting: "e", CriticalAdAdvSetting: "c", EnableAnomalyAlertSuppression: "0,0,0",
		StatusDisplayNames: []*models.DataPointStatusDisplayName{{StatusDisplayName: "idle", Operator: "EQ", MetricValue: "0"}}}
	collectInterval, collectMethod := int32(60), "openmetrics"
	in := &models.Datasource{Name: str("m"), CollectInterval: &collectInterval, CollectMethod: &collectMethod, CollectorAttribute: ca,
		AutoDiscoveryConfig: &models.AutoDiscoveryConfiguration{Method: method, ShowDeletedInstanceDays: 7}, DataPoints: []*models.DataPoint{dp}}

	d := schema.TestResourceDataRaw(t, DatasourceSchema(), map[string]interface{}{})
	SetDatasourceResourceData(d, in)
	out := DatasourceModel(d)

	if !reflect.DeepEqual(out.CollectorAttribute, ca) {
		t.Errorf("collector attribute\n got %+v\nwant %+v", out.CollectorAttribute, ca)
	}
	if !reflect.DeepEqual(out.AutoDiscoveryConfig.Method, method) {
		t.Errorf("discovery method\n got %+v\nwant %+v", out.AutoDiscoveryConfig.Method, method)
	}
	if out.AutoDiscoveryConfig.ShowDeletedInstanceDays != 7 {
		t.Errorf("show_deleted_instance_days: %d", out.AutoDiscoveryConfig.ShowDeletedInstanceDays)
	}
	if !reflect.DeepEqual(out.DataPoints, []*models.DataPoint{dp}) {
		t.Errorf("datapoint\n got %+v\nwant %+v", out.DataPoints[0], dp)
	}
}
