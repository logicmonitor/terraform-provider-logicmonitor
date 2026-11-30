package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// AutoDiscoveryMethod is polymorphic on name: set the attributes of that method (ad_openmetrics: url, metric_name, instance_label ...; ad_script: groovy_script, type ...).
func AutoDiscoveryMethodSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"url": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"headers": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"connect_timeout": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"read_timeout": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"follow_redirect": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"metric_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"instance_label": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"instance_property_tags": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"group_label": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"groovy_script": {
			Type: schema.TypeString,
			Optional: true,
			DiffSuppressFunc: utils.SuppressTrailingWhitespace,
		},
		
		"type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"linux_cmdline": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"linux_script": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"win_cmdline": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"win_script": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"oid": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"description_oid": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"lookup_oid": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"discovery_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"enable_snmp_ilp": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"ilp": {
			Type: schema.TypeList,
			Elem: &schema.Schema{Type: schema.TypeMap, Elem: &schema.Schema{Type: schema.TypeString}},
			Optional: true,
		},
		
		"wmi_class": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"property": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"namespace": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"enable_wmi_class_ilp": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"enable_linked_class_ilp": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"path": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"ports": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"timeout": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"uri": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"regex": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"use_ssl": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"case_sensitive": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"sid": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"query": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"separator": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"category": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"obj_regex": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"entity": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"node_dimension": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"cluster_dimension": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"cluster_dimension_value": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"period": {
			Type: schema.TypeString,
			Optional: true,
		},
		
	}
}

func SetAutoDiscoveryMethodSubResourceData(m []*models.AutoDiscoveryMethod) (d []*map[string]interface{}) {
	for _, autoDiscoveryMethod := range m {
		if autoDiscoveryMethod != nil {
			properties := make(map[string]interface{})
			properties["name"] = autoDiscoveryMethod.Name
			properties["url"] = autoDiscoveryMethod.URL
			properties["headers"] = autoDiscoveryMethod.Headers
			properties["connect_timeout"] = autoDiscoveryMethod.ConnectTimeout
			properties["read_timeout"] = autoDiscoveryMethod.ReadTimeout
			properties["follow_redirect"] = autoDiscoveryMethod.FollowRedirect
			properties["metric_name"] = autoDiscoveryMethod.MetricName
			properties["instance_label"] = autoDiscoveryMethod.InstanceLabel
			properties["instance_property_tags"] = autoDiscoveryMethod.InstancePropertyTags
			properties["group_label"] = autoDiscoveryMethod.GroupLabel
			properties["groovy_script"] = autoDiscoveryMethod.GroovyScript
			properties["type"] = autoDiscoveryMethod.Type
			properties["linux_cmdline"] = autoDiscoveryMethod.LinuxCmdline
			properties["linux_script"] = autoDiscoveryMethod.LinuxScript
			properties["win_cmdline"] = autoDiscoveryMethod.WinCmdline
			properties["win_script"] = autoDiscoveryMethod.WinScript
			properties["oid"] = autoDiscoveryMethod.OID
			properties["description_oid"] = autoDiscoveryMethod.DescriptionOID
			properties["lookup_oid"] = autoDiscoveryMethod.LookupOID
			properties["discovery_type"] = autoDiscoveryMethod.DiscoveryType
			properties["enable_snmp_ilp"] = autoDiscoveryMethod.EnableSNMPILP
			properties["ilp"] = autoDiscoveryMethod.ILP
			properties["wmi_class"] = autoDiscoveryMethod.WmiClass
			properties["property"] = autoDiscoveryMethod.Property
			properties["namespace"] = autoDiscoveryMethod.Namespace
			properties["enable_wmi_class_ilp"] = autoDiscoveryMethod.EnableWmiClassILP
			properties["enable_linked_class_ilp"] = autoDiscoveryMethod.EnableLinkedClassILP
			properties["path"] = autoDiscoveryMethod.Path
			properties["ports"] = autoDiscoveryMethod.Ports
			properties["timeout"] = autoDiscoveryMethod.Timeout
			properties["uri"] = autoDiscoveryMethod.URI
			properties["regex"] = autoDiscoveryMethod.Regex
			properties["use_ssl"] = autoDiscoveryMethod.UseSSL
			properties["case_sensitive"] = autoDiscoveryMethod.CaseSensitive
			properties["sid"] = autoDiscoveryMethod.Sid
			properties["query"] = autoDiscoveryMethod.Query
			properties["separator"] = autoDiscoveryMethod.Separator
			properties["category"] = autoDiscoveryMethod.Category
			properties["obj_regex"] = autoDiscoveryMethod.ObjRegex
			properties["entity"] = autoDiscoveryMethod.Entity
			properties["node_dimension"] = autoDiscoveryMethod.NodeDimension
			properties["cluster_dimension"] = autoDiscoveryMethod.ClusterDimension
			properties["cluster_dimension_value"] = autoDiscoveryMethod.ClusterDimensionValue
			properties["period"] = autoDiscoveryMethod.Period
			d = append(d, &properties)
		}
	}
	return
}

func AutoDiscoveryMethodModel(d map[string]interface{}) *models.AutoDiscoveryMethod {
	// assume that the incoming map only contains the relevant resource data
	name := d["name"].(string)
	url := d["url"].(string)
	headers := d["headers"].(string)
	connectTimeout := int32(d["connect_timeout"].(int))
	readTimeout := int32(d["read_timeout"].(int))
	followRedirect := d["follow_redirect"].(bool)
	metricName := d["metric_name"].(string)
	instanceLabel := d["instance_label"].(string)
	instancePropertyTags := d["instance_property_tags"].(string)
	groupLabel := d["group_label"].(string)
	groovyScript := d["groovy_script"].(string)
	typeVar := d["type"].(string)
	linuxCmdline := d["linux_cmdline"].(string)
	linuxScript := d["linux_script"].(string)
	winCmdline := d["win_cmdline"].(string)
	winScript := d["win_script"].(string)
	oid := d["oid"].(string)
	descriptionOid := d["description_oid"].(string)
	lookupOid := d["lookup_oid"].(string)
	discoveryType := d["discovery_type"].(string)
	enableSnmpIlp := d["enable_snmp_ilp"].(bool)
	var ilp []map[string]string // nil when empty, like the API model
	for _, v := range d["ilp"].([]interface{}) {
		entry := map[string]string{}
		for k, x := range v.(map[string]interface{}) {
			entry[k] = x.(string)
		}
		ilp = append(ilp, entry)
	}
	wmiClass := d["wmi_class"].(string)
	property := d["property"].(string)
	namespace := d["namespace"].(string)
	enableWmiClassIlp := d["enable_wmi_class_ilp"].(bool)
	enableLinkedClassIlp := d["enable_linked_class_ilp"].(bool)
	path := d["path"].(string)
	ports := d["ports"].(string)
	timeout := int32(d["timeout"].(int))
	uri := d["uri"].(string)
	regex := d["regex"].(string)
	useSsl := d["use_ssl"].(bool)
	caseSensitive := d["case_sensitive"].(bool)
	sid := d["sid"].(string)
	query := d["query"].(string)
	separator := d["separator"].(string)
	category := d["category"].(string)
	objRegex := d["obj_regex"].(string)
	entity := d["entity"].(string)
	nodeDimension := d["node_dimension"].(string)
	clusterDimension := d["cluster_dimension"].(string)
	clusterDimensionValue := d["cluster_dimension_value"].(string)
	period := d["period"].(string)
	
	return &models.AutoDiscoveryMethod {
		Name: &name,
		URL: url,
		Headers: headers,
		ConnectTimeout: connectTimeout,
		ReadTimeout: readTimeout,
		FollowRedirect: followRedirect,
		MetricName: metricName,
		InstanceLabel: instanceLabel,
		InstancePropertyTags: instancePropertyTags,
		GroupLabel: groupLabel,
		GroovyScript: groovyScript,
		Type: typeVar,
		LinuxCmdline: linuxCmdline,
		LinuxScript: linuxScript,
		WinCmdline: winCmdline,
		WinScript: winScript,
		OID: oid,
		DescriptionOID: descriptionOid,
		LookupOID: lookupOid,
		DiscoveryType: discoveryType,
		EnableSNMPILP: enableSnmpIlp,
		ILP: ilp,
		WmiClass: wmiClass,
		Property: property,
		Namespace: namespace,
		EnableWmiClassILP: enableWmiClassIlp,
		EnableLinkedClassILP: enableLinkedClassIlp,
		Path: path,
		Ports: ports,
		Timeout: timeout,
		URI: uri,
		Regex: regex,
		UseSSL: useSsl,
		CaseSensitive: caseSensitive,
		Sid: sid,
		Query: query,
		Separator: separator,
		Category: category,
		ObjRegex: objRegex,
		Entity: entity,
		NodeDimension: nodeDimension,
		ClusterDimension: clusterDimension,
		ClusterDimensionValue: clusterDimensionValue,
		Period: period,
	}
}

func GetAutoDiscoveryMethodPropertyFields() (t []string) {
	return []string{
		"name",
		"url",
		"headers",
		"connect_timeout",
		"read_timeout",
		"follow_redirect",
		"metric_name",
		"instance_label",
		"instance_property_tags",
		"group_label",
		"groovy_script",
		"type",
		"linux_cmdline",
		"linux_script",
		"win_cmdline",
		"win_script",
		"oid",
		"description_oid",
		"lookup_oid",
		"discovery_type",
		"enable_snmp_ilp",
		"ilp",
		"wmi_class",
		"property",
		"namespace",
		"enable_wmi_class_ilp",
		"enable_linked_class_ilp",
		"path",
		"ports",
		"timeout",
		"uri",
		"regex",
		"use_ssl",
		"case_sensitive",
		"sid",
		"query",
		"separator",
		"category",
		"obj_regex",
		"entity",
		"node_dimension",
		"cluster_dimension",
		"cluster_dimension_value",
		"period",
	}
}