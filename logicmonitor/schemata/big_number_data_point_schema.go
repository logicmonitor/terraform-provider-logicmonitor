package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func BigNumberDataPointSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"aggregate_function": {
			Type: schema.TypeString,
			Optional: true,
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
			Type: schema.TypeString,
			Required: true,
		},
		
		"device_group_full_path": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"instance_name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
	}
}

func SetBigNumberDataPointSubResourceData(m []*models.BigNumberDataPoint) (d []*map[string]interface{}) {
	for _, bigNumberDataPoint := range m {
		if bigNumberDataPoint != nil {
			properties := make(map[string]interface{})
			properties["aggregate_function"] = bigNumberDataPoint.AggregateFunction
			properties["data_point_id"] = bigNumberDataPoint.DataPointID
			properties["data_point_name"] = bigNumberDataPoint.DataPointName
			properties["data_source_full_name"] = bigNumberDataPoint.DataSourceFullName
			properties["data_source_id"] = bigNumberDataPoint.DataSourceID
			properties["device_display_name"] = bigNumberDataPoint.DeviceDisplayName
			properties["device_group_full_path"] = bigNumberDataPoint.DeviceGroupFullPath
			properties["instance_name"] = bigNumberDataPoint.InstanceName
			properties["name"] = bigNumberDataPoint.Name
			properties["type"] = bigNumberDataPoint.Type
			d = append(d, &properties)
		}
	}
	return
}

func BigNumberDataPointModel(d map[string]interface{}) *models.BigNumberDataPoint {
	// assume that the incoming map only contains the relevant resource data
	aggregateFunction := utils.StringFromMap(d, "aggregate_function")
	dataPointID := int32(utils.IntFromMap(d, "data_point_id"))
	dataPointName := utils.StringFromMap(d, "data_point_name")
	dataSourceFullName := utils.StringFromMap(d, "data_source_full_name")
	dataSourceID := int32(utils.IntFromMap(d, "data_source_id"))
	deviceDisplayName := utils.StringFromMap(d, "device_display_name")
	deviceGroupFullPath := utils.StringFromMap(d, "device_group_full_path")
	instanceName := utils.StringFromMap(d, "instance_name")
	name := utils.StringFromMap(d, "name")
	typeVar := utils.StringFromMap(d, "type")
	
	return &models.BigNumberDataPoint {
		AggregateFunction: aggregateFunction,
		DataPointID: dataPointID,
		DataPointName: dataPointName,
		DataSourceFullName: dataSourceFullName,
		DataSourceID: dataSourceID,
		DeviceDisplayName: &deviceDisplayName,
		DeviceGroupFullPath: &deviceGroupFullPath,
		InstanceName: &instanceName,
		Name: &name,
		Type: typeVar,
	}
}

func GetBigNumberDataPointPropertyFields() (t []string) {
	return []string{
		"aggregate_function",
		"data_point_id",
		"data_point_name",
		"data_source_full_name",
		"data_source_id",
		"device_display_name",
		"device_group_full_path",
		"instance_name",
		"name",
		"type",
	}
}