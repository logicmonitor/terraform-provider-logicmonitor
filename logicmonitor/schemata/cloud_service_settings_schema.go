package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func CloudServiceSettingsSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"custom_n_s_p_schedule": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"dead_operation": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"device_display_name_template": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"disable_stop_terminate_host_monitor": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"disable_terminated_host_alerting": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"monitoring_region_infos": {
			Type: schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Set:      schema.HashString,
			Optional: true,
		},
		
		"monitoring_regions": {
			Type: schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Set:      schema.HashString,
			Optional: true,
		},
		
		"name_filter": {
			Type: schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Set:      schema.HashString,
			Optional: true,
		},
		
		"normal_collector_config": {
			Type: schema.TypeList, //GoType: CloudNormalCollectorConfig
			Elem: &schema.Resource{
				Schema: CloudNormalCollectorConfigSchema(),
			},
			Optional: true,
		},
		
		"select_all": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"tags": {
			Type: schema.TypeList, //GoType: []*CloudTagFilter
			Elem: &schema.Resource{
				Schema: CloudTagFilterSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"use_default": {
			Type: schema.TypeBool,
			Required: true,
		},
		
	}
}

func SetCloudServiceSettingsSubResourceData(m []*models.CloudServiceSettings) (d []*map[string]interface{}) {
	for _, cloudServiceSettings := range m {
		if cloudServiceSettings != nil {
			properties := make(map[string]interface{})
			properties["custom_n_s_p_schedule"] = cloudServiceSettings.CustomNSPSchedule
			properties["dead_operation"] = cloudServiceSettings.DeadOperation
			properties["device_display_name_template"] = cloudServiceSettings.DeviceDisplayNameTemplate
			properties["disable_stop_terminate_host_monitor"] = cloudServiceSettings.DisableStopTerminateHostMonitor
			properties["disable_terminated_host_alerting"] = cloudServiceSettings.DisableTerminatedHostAlerting
			properties["monitoring_region_infos"] = cloudServiceSettings.MonitoringRegionInfos
			properties["monitoring_regions"] = cloudServiceSettings.MonitoringRegions
			properties["name_filter"] = cloudServiceSettings.NameFilter
			properties["normal_collector_config"] = SetCloudNormalCollectorConfigSubResourceData([]*models.CloudNormalCollectorConfig{cloudServiceSettings.NormalCollectorConfig})
			properties["select_all"] = cloudServiceSettings.SelectAll
			properties["tags"] = SetCloudTagFilterSubResourceData(cloudServiceSettings.Tags)
			properties["use_default"] = cloudServiceSettings.UseDefault
			d = append(d, &properties)
		}
	}
	return
}

func CloudServiceSettingsModel(d map[string]interface{}) *models.CloudServiceSettings {
	// assume that the incoming map only contains the relevant resource data
	customNSPSchedule := utils.StringFromMap(d, "custom_n_s_p_schedule")
	deadOperation := utils.StringFromMap(d, "dead_operation")
	deviceDisplayNameTemplate := utils.StringFromMap(d, "device_display_name_template")
	disableStopTerminateHostMonitor := utils.BoolFromMap(d, "disable_stop_terminate_host_monitor")
	disableTerminatedHostAlerting := utils.BoolFromMap(d, "disable_terminated_host_alerting")
	monitoringRegionInfos := utils.StringSliceFromValue(d["monitoring_region_infos"])
	monitoringRegions := utils.StringSliceFromValue(d["monitoring_regions"])
	nameFilter := utils.StringSliceFromValue(d["name_filter"])
	var normalCollectorConfig *models.CloudNormalCollectorConfig = nil
	normalCollectorConfigList := utils.InterfaceSliceFromValue(d["normal_collector_config"])
	if len(normalCollectorConfigList) > 0 { // len(nil) = 0
		normalCollectorConfig = CloudNormalCollectorConfigModel(utils.MapFromValue(normalCollectorConfigList[0]))
	}
	selectAll := utils.BoolFromMap(d, "select_all")
	tags := utils.GetCloudTagFilters(utils.InterfaceSliceFromValue(d["tags"]))
	useDefault := utils.BoolFromMap(d, "use_default")
	
	return &models.CloudServiceSettings {
		CustomNSPSchedule: customNSPSchedule,
		DeadOperation: deadOperation,
		DeviceDisplayNameTemplate: deviceDisplayNameTemplate,
		DisableStopTerminateHostMonitor: disableStopTerminateHostMonitor,
		DisableTerminatedHostAlerting: disableTerminatedHostAlerting,
		MonitoringRegionInfos: monitoringRegionInfos,
		MonitoringRegions: monitoringRegions,
		NameFilter: nameFilter,
		NormalCollectorConfig: normalCollectorConfig,
		SelectAll: selectAll,
		Tags: tags,
		UseDefault: &useDefault,
	}
}

func GetCloudServiceSettingsPropertyFields() (t []string) {
	return []string{
		"custom_n_s_p_schedule",
		"dead_operation",
		"device_display_name_template",
		"disable_stop_terminate_host_monitor",
		"disable_terminated_host_alerting",
		"monitoring_region_infos",
		"monitoring_regions",
		"name_filter",
		"normal_collector_config",
		"select_all",
		"tags",
		"use_default",
	}
}