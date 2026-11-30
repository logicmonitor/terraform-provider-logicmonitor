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
	}
}