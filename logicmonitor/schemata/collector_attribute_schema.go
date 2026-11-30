package schemata

import (
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Scripts are in the collector_script block.
// CollectorAttribute is polymorphic on name: set the attributes of that collector (openmetrics: url, headers, timeouts; webpage: ip, port, request ...).
func CollectorAttributeSchema() map[string]*schema.Schema {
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
		
		"ip": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"port": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"request": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"use_ssl": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
	}
}

func SetCollectorAttributeSubResourceData(m []*models.CollectorAttribute) (d []*map[string]interface{}) {
	for _, collectorAttribute := range m {
		if collectorAttribute != nil {
			properties := make(map[string]interface{})
			properties["name"] = collectorAttribute.Name
			properties["url"] = collectorAttribute.URL
			properties["headers"] = collectorAttribute.Headers
			properties["connect_timeout"] = collectorAttribute.ConnectTimeout
			properties["read_timeout"] = collectorAttribute.ReadTimeout
			properties["follow_redirect"] = collectorAttribute.FollowRedirect
			properties["ip"] = collectorAttribute.IP
			properties["port"] = collectorAttribute.Port
			properties["request"] = collectorAttribute.Request
			properties["use_ssl"] = collectorAttribute.UseSSL
			d = append(d, &properties)
		}
	}
	return
}

func CollectorAttributeModel(d map[string]interface{}) *models.CollectorAttribute {
	// assume that the incoming map only contains the relevant resource data
	name := d["name"].(string)
	url := d["url"].(string)
	headers := d["headers"].(string)
	connectTimeout := int32(d["connect_timeout"].(int))
	readTimeout := int32(d["read_timeout"].(int))
	followRedirect := d["follow_redirect"].(bool)
	ip := d["ip"].(string)
	port := d["port"].(string)
	request := d["request"].(string)
	useSsl := d["use_ssl"].(bool)
	
	return &models.CollectorAttribute {
		Name: &name,
		URL: url,
		Headers: headers,
		ConnectTimeout: connectTimeout,
		ReadTimeout: readTimeout,
		FollowRedirect: followRedirect,
		IP: ip,
		Port: port,
		Request: request,
		UseSSL: useSsl,
	}
}

func GetCollectorAttributePropertyFields() (t []string) {
	return []string{
		"name",
		"url",
		"headers",
		"connect_timeout",
		"read_timeout",
		"follow_redirect",
		"ip",
		"port",
		"request",
		"use_ssl",
	}
}