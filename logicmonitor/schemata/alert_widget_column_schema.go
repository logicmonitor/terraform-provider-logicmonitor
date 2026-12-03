package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func AlertWidgetColumnSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"column_key": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"column_label": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"column_size": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"component_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_path": {
			Type: schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Set:      schema.HashString,
			Optional: true,
		},
		
		"is_sortable": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"min_size": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"passthrough_props": {
			Type: schema.TypeList, //GoType: AlertWidgetColumnPassthroughProps
			Elem: &schema.Resource{
				Schema: AlertWidgetColumnPassthroughPropsSchema(),
			},
			Optional: true,
		},
		
		"visible": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
	}
}

func SetAlertWidgetColumnSubResourceData(m []*models.AlertWidgetColumn) (d []*map[string]interface{}) {
	for _, alertWidgetColumn := range m {
		if alertWidgetColumn != nil {
			properties := make(map[string]interface{})
			properties["column_key"] = alertWidgetColumn.ColumnKey
			properties["column_label"] = alertWidgetColumn.ColumnLabel
			properties["column_size"] = alertWidgetColumn.ColumnSize
			properties["component_name"] = alertWidgetColumn.ComponentName
			properties["data_path"] = alertWidgetColumn.DataPath
			properties["is_sortable"] = alertWidgetColumn.IsSortable
			properties["min_size"] = alertWidgetColumn.MinSize
			properties["passthrough_props"] = SetAlertWidgetColumnPassthroughPropsSubResourceData([]*models.AlertWidgetColumnPassthroughProps{alertWidgetColumn.PassthroughProps})
			properties["visible"] = alertWidgetColumn.Visible
			d = append(d, &properties)
		}
	}
	return
}

func AlertWidgetColumnModel(d map[string]interface{}) *models.AlertWidgetColumn {
	// assume that the incoming map only contains the relevant resource data
	columnKey := utils.StringFromMap(d, "column_key")
	columnLabel := utils.StringFromMap(d, "column_label")
	columnSize := int32(utils.IntFromMap(d, "column_size"))
	componentName := utils.StringFromMap(d, "component_name")
	dataPath := utils.StringSliceFromValue(d["data_path"])
	isSortable := utils.BoolFromMap(d, "is_sortable")
	minSize := int32(utils.IntFromMap(d, "min_size"))
	var passthroughProps *models.AlertWidgetColumnPassthroughProps = nil
	passthroughPropsList := utils.InterfaceSliceFromValue(d["passthrough_props"])
	if len(passthroughPropsList) > 0 { // len(nil) = 0
		passthroughProps = AlertWidgetColumnPassthroughPropsModel(utils.MapFromValue(passthroughPropsList[0]))
	}
	visible := utils.BoolFromMap(d, "visible")
	
	return &models.AlertWidgetColumn {
		ColumnKey: columnKey,
		ColumnLabel: columnLabel,
		ColumnSize: columnSize,
		ComponentName: componentName,
		DataPath: dataPath,
		IsSortable: isSortable,
		MinSize: minSize,
		PassthroughProps: passthroughProps,
		Visible: visible,
	}
}

func GetAlertWidgetColumnPropertyFields() (t []string) {
	return []string{
		"column_key",
		"column_label",
		"column_size",
		"component_name",
		"data_path",
		"is_sortable",
		"min_size",
		"passthrough_props",
		"visible",
	}
}