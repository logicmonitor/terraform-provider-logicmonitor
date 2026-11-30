package schemata

import (
	"reflect"
	"testing"

	"terraform-provider-logicmonitor/models"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The jmx/wmi/ping/cloud collector fields and the ad_snmp/ad_wmi/ad_jmx/ad_port/ad_http/ad_jdbc/ad_pdh/ad_xen/
// ad_cloudwatch method fields must survive API model -> Terraform state -> API model.
func TestMoreCollectorFieldsRoundTrip(t *testing.T) {
	ca := &models.CollectorAttribute{Name: str("wmi"), Period: -1, QueryURL: "service:jmx:local", Namespace: "CIMV2",
		QueryClass: "Win32_PerfRawData_PerfOS_Memory", QueryIndex: "@", QueryValue: "##WILDVALUE##", TargetPath: "t",
		MethodName: "m", MethodInputs: "i", Type: "query", SendPkts: 10, IP: "dns"}
	method := &models.AutoDiscoveryMethod{Name: str("ad_snmp"), OID: ".1.3.6.1.2.1.2.2.1.2", DescriptionOID: ".1.3.6.1.2.1.31.1.1.1.18",
		LookupOID: ".1.3", DiscoveryType: "value", EnableSNMPILP: true,
		ILP: []map[string]string{{"OID": ".1.3.6.1.4.1.1916.1.1.2.2.1.6.1", "name": "auto.Serial_Number", "method": "get"}, {"OID": ".2", "name": "auto.Type", "method": "get"}},
		WmiClass: "Win32_Volume", Property: "name", Namespace: "CIMV2", EnableWmiClassILP: true, EnableLinkedClassILP: true,
		Path: "java.lang:type=Memory", Ports: "9010", Timeout: 10, URI: "/server-status", Regex: "Apache", UseSSL: true,
		CaseSensitive: true, Sid: "s", Query: "show slave status;", Separator: ":", Category: "Terminal Services", ObjRegex: ".*",
		Entity: "cpu", NodeDimension: "Node", ClusterDimension: "Broker", ClusterDimensionValue: "b-1", Period: "300"}
	collectInterval, collectMethod := int32(60), "wmi"
	in := &models.Datasource{Name: str("m"), CollectInterval: &collectInterval, CollectMethod: &collectMethod, CollectorAttribute: ca,
		AutoDiscoveryConfig: &models.AutoDiscoveryConfiguration{Method: method}}

	d := schema.TestResourceDataRaw(t, DatasourceSchema(), map[string]interface{}{})
	SetDatasourceResourceData(d, in)
	out := DatasourceModel(d)
	if !reflect.DeepEqual(out.CollectorAttribute, ca) {
		t.Errorf("collector attribute\n got %+v\nwant %+v", out.CollectorAttribute, ca)
	}
	if !reflect.DeepEqual(out.AutoDiscoveryConfig.Method, method) {
		t.Errorf("discovery method\n got %+v\nwant %+v", out.AutoDiscoveryConfig.Method, method)
	}
}
