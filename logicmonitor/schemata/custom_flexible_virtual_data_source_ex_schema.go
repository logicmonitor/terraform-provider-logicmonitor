package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func CustomFlexibleVirtualDataSourceExSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"aggregate_function": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"consolidate_function": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"custom_graph_id": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"data_point_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"data_point_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_source_full_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_source_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_display_name": {
			Type: schema.TypeList, //GoType: GlobMatchToggle
			Elem: &schema.Resource{
				Schema: GlobMatchToggleSchema(),
			},
			Required: true,
		},
		
		"device_group_full_path": {
			Type: schema.TypeList, //GoType: GlobMatchToggle
			Elem: &schema.Resource{
				Schema: GlobMatchToggleSchema(),
			},
			Required: true,
		},
		
		"display": {
			Type: schema.TypeList, //GoType: GraphDisplay
			Elem: &schema.Resource{
				Schema: GraphDisplaySchema(),
			},
			Required: true,
		},
		
		"id": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"instance_name": {
			Type: schema.TypeList, //GoType: GlobMatchToggle
			Elem: &schema.Resource{
				Schema: GlobMatchToggleSchema(),
			},
			Required: true,
		},
		
		"is_valid_exp": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"is_virtual_datapoint": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
	}
}

func SetCustomFlexibleVirtualDataSourceExSubResourceData(m []*models.CustomFlexibleVirtualDataSourceEx) (d []*map[string]interface{}) {
	for _, customFlexibleVirtualDataSourceEx := range m {
		if customFlexibleVirtualDataSourceEx != nil {
			properties := make(map[string]interface{})
			properties["aggregate_function"] = customFlexibleVirtualDataSourceEx.AggregateFunction
			properties["consolidate_function"] = customFlexibleVirtualDataSourceEx.ConsolidateFunction
			properties["custom_graph_id"] = customFlexibleVirtualDataSourceEx.CustomGraphID
			properties["data_point_id"] = customFlexibleVirtualDataSourceEx.DataPointID
			properties["data_point_name"] = customFlexibleVirtualDataSourceEx.DataPointName
			properties["data_source_full_name"] = customFlexibleVirtualDataSourceEx.DataSourceFullName
			properties["data_source_id"] = customFlexibleVirtualDataSourceEx.DataSourceID
			properties["device_display_name"] = SetGlobMatchToggleSubResourceData([]*models.GlobMatchToggle{customFlexibleVirtualDataSourceEx.DeviceDisplayName})
			properties["device_group_full_path"] = SetGlobMatchToggleSubResourceData([]*models.GlobMatchToggle{customFlexibleVirtualDataSourceEx.DeviceGroupFullPath})
			properties["display"] = SetGraphDisplaySubResourceData([]*models.GraphDisplay{customFlexibleVirtualDataSourceEx.Display})
			properties["id"] = customFlexibleVirtualDataSourceEx.ID
			properties["instance_name"] = SetGlobMatchToggleSubResourceData([]*models.GlobMatchToggle{customFlexibleVirtualDataSourceEx.InstanceName})
			properties["is_valid_exp"] = customFlexibleVirtualDataSourceEx.IsValidExp
			properties["is_virtual_datapoint"] = customFlexibleVirtualDataSourceEx.IsVirtualDatapoint
			properties["name"] = customFlexibleVirtualDataSourceEx.Name
			d = append(d, &properties)
		}
	}
	return
}

func CustomFlexibleVirtualDataSourceExModel(d map[string]interface{}) *models.CustomFlexibleVirtualDataSourceEx {
	// assume that the incoming map only contains the relevant resource data
	aggregateFunction := utils.StringFromMap(d, "aggregate_function")
	consolidateFunction := utils.StringFromMap(d, "consolidate_function")
	dataPointID := int32(utils.IntFromMap(d, "data_point_id"))
	dataPointName := utils.StringFromMap(d, "data_point_name")
	dataSourceFullName := utils.StringFromMap(d, "data_source_full_name")
	dataSourceID := int32(utils.IntFromMap(d, "data_source_id"))
	var deviceDisplayName *models.GlobMatchToggle = nil
	deviceDisplayNameList := utils.InterfaceSliceFromValue(d["device_display_name"])
	if len(deviceDisplayNameList) > 0 { // len(nil) = 0
		deviceDisplayName = GlobMatchToggleModel(utils.MapFromValue(deviceDisplayNameList[0]))
	}
	var deviceGroupFullPath *models.GlobMatchToggle = nil
	deviceGroupFullPathList := utils.InterfaceSliceFromValue(d["device_group_full_path"])
	if len(deviceGroupFullPathList) > 0 { // len(nil) = 0
		deviceGroupFullPath = GlobMatchToggleModel(utils.MapFromValue(deviceGroupFullPathList[0]))
	}
	var display *models.GraphDisplay = nil
	displayList := utils.InterfaceSliceFromValue(d["display"])
	if len(displayList) > 0 { // len(nil) = 0
		display = GraphDisplayModel(utils.MapFromValue(displayList[0]))
	}
	id := int32(utils.IntFromMap(d, "id"))
	var instanceName *models.GlobMatchToggle = nil
	instanceNameList := utils.InterfaceSliceFromValue(d["instance_name"])
	if len(instanceNameList) > 0 { // len(nil) = 0
		instanceName = GlobMatchToggleModel(utils.MapFromValue(instanceNameList[0]))
	}
	isValidExp := utils.BoolFromMap(d, "is_valid_exp")
	isVirtualDatapoint := utils.BoolFromMap(d, "is_virtual_datapoint")
	name := utils.StringFromMap(d, "name")
	
	return &models.CustomFlexibleVirtualDataSourceEx {
		AggregateFunction: aggregateFunction,
		ConsolidateFunction: consolidateFunction,
		DataPointID: dataPointID,
		DataPointName: dataPointName,
		DataSourceFullName: dataSourceFullName,
		DataSourceID: dataSourceID,
		DeviceDisplayName: deviceDisplayName,
		DeviceGroupFullPath: deviceGroupFullPath,
		Display: display,
		ID: id,
		InstanceName: instanceName,
		IsValidExp: isValidExp,
		IsVirtualDatapoint: isVirtualDatapoint,
		Name: &name,
	}
}

func GetCustomFlexibleVirtualDataSourceExPropertyFields() (t []string) {
	return []string{
		"aggregate_function",
		"consolidate_function",
		"data_point_id",
		"data_point_name",
		"data_source_full_name",
		"data_source_id",
		"device_display_name",
		"device_group_full_path",
		"display",
		"id",
		"instance_name",
		"is_valid_exp",
		"is_virtual_datapoint",
		"name",
	}
}