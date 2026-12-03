package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func WidgetTokenSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"inherit_list": {
			Type: schema.TypeList, //GoType: []*WidgetTokenInheritance
			Elem: &schema.Resource{
				Schema: WidgetTokenInheritanceSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"type": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"value": {
			Type: schema.TypeString,
			Optional: true,
		},
		
	}
}

func SetWidgetTokenSubResourceData(m []*models.WidgetToken) (d []*map[string]interface{}) {
	for _, widgetToken := range m {
		if widgetToken != nil {
			properties := make(map[string]interface{})
			properties["inherit_list"] = SetWidgetTokenInheritanceSubResourceData(widgetToken.InheritList)
			properties["name"] = widgetToken.Name
			properties["type"] = widgetToken.Type
			properties["value"] = widgetToken.Value
			d = append(d, &properties)
		}
	}
	return
}

func WidgetTokenModel(d map[string]interface{}) *models.WidgetToken {
	// assume that the incoming map only contains the relevant resource data
	inheritList := utils.TypedSlice[*models.WidgetTokenInheritance](d["inherit_list"])
	name := utils.StringFromMap(d, "name")
	value := utils.StringFromMap(d, "value")
	
	return &models.WidgetToken {
		InheritList: inheritList,
		Name: name,
		Value: value,
	}
}

func GetWidgetTokenPropertyFields() (t []string) {
	return []string{
		"inherit_list",
		"name",
		"value",
	}
}