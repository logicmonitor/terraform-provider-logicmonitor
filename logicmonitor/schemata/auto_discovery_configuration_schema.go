package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func AutoDiscoveryConfigurationSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"data_source_name": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"delete_inactive_instance": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"disable_instance": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"filters": {
			Type: schema.TypeList, //GoType: []*AutoDiscoveryFilter
			Elem: &schema.Resource{
				Schema: AutoDiscoveryFilterSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"instance_auto_group_method": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"instance_auto_group_method_params": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"method": {
			Type: schema.TypeList, //GoType: AutoDiscoveryMethod
			Elem: &schema.Resource{
				Schema: AutoDiscoveryMethodSchema(),
			},
			Required: true,
		},
		
		"persistent_instance": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"schedule_interval": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"show_deleted_instance_days": {
			Type: schema.TypeInt,
			Optional: true,
			Computed: true,
		},
		
		"ad_script": {
			Type:             schema.TypeList,
			Optional:         true,
			Computed:         true,
			MaxItems:         1,
			DiffSuppressFunc: utils.SuppressDiscoveryScriptIfOmitted,
			Elem: &schema.Resource{
				Schema: utils.DiscoveryScriptSchema(),
			},
		},
	}
}

func SetAutoDiscoveryConfigurationSubResourceData(m []*models.AutoDiscoveryConfiguration) (d []*map[string]interface{}) {
	for _, autoDiscoveryConfiguration := range m {
		if autoDiscoveryConfiguration != nil {
			properties := make(map[string]interface{})
			properties["data_source_name"] = autoDiscoveryConfiguration.DataSourceName
			properties["delete_inactive_instance"] = autoDiscoveryConfiguration.DeleteInactiveInstance
			properties["disable_instance"] = autoDiscoveryConfiguration.DisableInstance
			properties["filters"] = SetAutoDiscoveryFilterSubResourceData(autoDiscoveryConfiguration.Filters)
			properties["instance_auto_group_method"] = autoDiscoveryConfiguration.InstanceAutoGroupMethod
			properties["instance_auto_group_method_params"] = autoDiscoveryConfiguration.InstanceAutoGroupMethodParams
			methodBlock, adScript := utils.DiscoveryMethodProperties(autoDiscoveryConfiguration.Method)
			properties["method"] = methodBlock
			properties["ad_script"] = adScript
			properties["persistent_instance"] = autoDiscoveryConfiguration.PersistentInstance
			properties["schedule_interval"] = autoDiscoveryConfiguration.ScheduleInterval
			properties["show_deleted_instance_days"] = autoDiscoveryConfiguration.ShowDeletedInstanceDays
			d = append(d, &properties)
		}
	}
	return
}

func AutoDiscoveryConfigurationModel(d map[string]interface{}) *models.AutoDiscoveryConfiguration {
	// assume that the incoming map only contains the relevant resource data
	deleteInactiveInstance := utils.BoolFromMap(d, "delete_inactive_instance")
	disableInstance := utils.BoolFromMap(d, "disable_instance")
	filters := utils.GetFilters(utils.InterfaceSliceFromValue(d["filters"]))

			
	instanceAutoGroupMethod := utils.StringFromMap(d, "instance_auto_group_method")
	instanceAutoGroupMethodParams := utils.StringFromMap(d, "instance_auto_group_method_params")
	method := utils.DiscoveryMethodFromConfig(d)
	persistentInstance := utils.BoolFromMap(d, "persistent_instance")
	scheduleInterval := int32(utils.IntFromMap(d, "schedule_interval"))
	showDeletedInstanceDays := int32(utils.IntFromMap(d, "show_deleted_instance_days"))
	
	return &models.AutoDiscoveryConfiguration {
		DeleteInactiveInstance: deleteInactiveInstance,
		DisableInstance: disableInstance,
		Filters: filters,
		InstanceAutoGroupMethod: instanceAutoGroupMethod,
		InstanceAutoGroupMethodParams: instanceAutoGroupMethodParams,
		Method: method,
		PersistentInstance: persistentInstance,
		ScheduleInterval: scheduleInterval,
		ShowDeletedInstanceDays: showDeletedInstanceDays,
	}
}

func GetAutoDiscoveryConfigurationPropertyFields() (t []string) {
	return []string{
		"delete_inactive_instance",
		"disable_instance",
		"filters",
		"instance_auto_group_method",
		"instance_auto_group_method_params",
		"method",
		"persistent_instance",
		"schedule_interval",
		"show_deleted_instance_days",
		"ad_script",
	}
}