package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func AutoDiscoveryMethodSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"groovy_script": {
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
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"type": {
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
			properties["groovy_script"] = autoDiscoveryMethod.GroovyScript
			properties["linux_cmdline"] = autoDiscoveryMethod.LinuxCmdline
			properties["linux_script"] = autoDiscoveryMethod.LinuxScript
			properties["name"] = autoDiscoveryMethod.Name
			properties["type"] = autoDiscoveryMethod.Type
			properties["win_cmdline"] = autoDiscoveryMethod.WinCmdline
			properties["win_script"] = autoDiscoveryMethod.WinScript
			d = append(d, &properties)
		}
	}
	return
}

func AutoDiscoveryMethodModel(d map[string]interface{}) *models.AutoDiscoveryMethod {
	// assume that the incoming map only contains the relevant resource data
	groovyScript := utils.StringFromMap(d, "groovy_script")
	linuxCmdline := utils.StringFromMap(d, "linux_cmdline")
	linuxScript := utils.StringFromMap(d, "linux_script")
	name := utils.StringFromMap(d, "name")
	typeVar := utils.StringFromMap(d, "type")
	winCmdline := utils.StringFromMap(d, "win_cmdline")
	winScript := utils.StringFromMap(d, "win_script")
	
	return &models.AutoDiscoveryMethod {
		GroovyScript: groovyScript,
		LinuxCmdline: linuxCmdline,
		LinuxScript: linuxScript,
		Name: &name,
		Type: typeVar,
		WinCmdline: winCmdline,
		WinScript: winScript,
	}
}

func GetAutoDiscoveryMethodPropertyFields() (t []string) {
	return []string{
		"groovy_script",
		"linux_cmdline",
		"linux_script",
		"name",
		"type",
		"win_cmdline",
		"win_script",
	}
}