package schemata

import (
	"strconv"
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DeviceGroupClusterAlertConfSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"alert_expr": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"count_by": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_point_description": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"data_point_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"data_point_name": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"data_source_display_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_source_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"disable_alerting": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"min_alert_level": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"suppress_ind_alert": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"threshold_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
	}
}


// Schema mapping representing the resource's respective datasource object defined in Terraform configuration
// Only difference between this and DeviceGroupClusterAlertConfSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceDeviceGroupClusterAlertConfSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"alert_expr": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"count_by": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_point_description": {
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
		
		"data_source_display_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_source_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"disable_alerting": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeInt,
			Computed: true,
			Optional: true,
		},
		
		"min_alert_level": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"suppress_ind_alert": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"threshold_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"filter": {
			Type:     schema.TypeString,
            Optional: true,
		},
	}
}

// DataSourceDeviceGroupClusterAlertConfListSchema is the schema of the plural "logicmonitor_device_group_cluster_alert_confs" data source.
// "items" holds one read-only entry per DeviceGroupClusterAlertConf matching "filter", with the same attributes as DataSourceDeviceGroupClusterAlertConfSchema().
func DataSourceDeviceGroupClusterAlertConfListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceDeviceGroupClusterAlertConfSchema()
	delete(itemSchema, "filter")

	return map[string]*schema.Schema{
		"filter": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"page_size": {
			Type:     schema.TypeInt,
			Optional: true,
			Default:  300,
		},
		"total": {
			Type:     schema.TypeInt,
			Computed: true,
		},
		"fields": {
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: utils.FieldNameValidator(itemSchema),
			},
		},
		"max_response_mb": {
			Type:         schema.TypeInt,
			Optional:     true,
			Default:      utils.DefaultMaxResponseMB,
			ValidateFunc: utils.ValidateIntRange(1, utils.MaxResponseMB),
		},
		"count_only": {
			Type:          schema.TypeBool,
			Optional:      true,
			Default:       false,
			ConflictsWith: []string{"fields"},
		},
		"items": {
			Type:     schema.TypeList,
			Computed: true,
			Elem:     &schema.Resource{Schema: ComputedOnlySchema(itemSchema)},
		},
	}
}

// DataSourceDeviceGroupClusterAlertConfAPIFieldNames maps each attribute of the plural
// "logicmonitor_device_group_cluster_alert_confs" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceDeviceGroupClusterAlertConfAPIFieldNames() map[string]string {
	return map[string]string{
		"alert_expr": "alertExpr",
		"count_by": "countBy",
		"data_point_description": "dataPointDescription",
		"data_point_id": "dataPointId",
		"data_point_name": "dataPointName",
		"data_source_display_name": "dataSourceDisplayName",
		"data_source_id": "dataSourceId",
		"device_group_id": "deviceGroupId",
		"disable_alerting": "disableAlerting",
		"id": "id",
		"min_alert_level": "minAlertLevel",
		"suppress_ind_alert": "suppressIndAlert",
		"threshold_type": "thresholdType",
	}
}

func SetDeviceGroupClusterAlertConfResourceData(d *schema.ResourceData, m *models.DeviceGroupClusterAlertConf) {
	d.Set("alert_expr", m.AlertExpr)
	d.Set("count_by", m.CountBy)
	d.Set("data_point_description", m.DataPointDescription)
	d.Set("data_point_id", m.DataPointID)
	d.Set("data_point_name", m.DataPointName)
	d.Set("data_source_display_name", m.DataSourceDisplayName)
	d.Set("data_source_id", m.DataSourceID)
	d.Set("device_group_id", m.DeviceGroupID)
	d.Set("disable_alerting", m.DisableAlerting)
	d.Set("id", strconv.Itoa(int(m.ID)))
	d.Set("min_alert_level", m.MinAlertLevel)
	d.Set("suppress_ind_alert", m.SuppressIndAlert)
	d.Set("threshold_type", m.ThresholdType)
}

func SetDeviceGroupClusterAlertConfSubResourceData(m []*models.DeviceGroupClusterAlertConf) (d []*map[string]interface{}) {
	for _, deviceGroupClusterAlertConf := range m {
		if deviceGroupClusterAlertConf != nil {
			properties := make(map[string]interface{})
			properties["alert_expr"] = deviceGroupClusterAlertConf.AlertExpr
			properties["count_by"] = deviceGroupClusterAlertConf.CountBy
			properties["data_point_description"] = deviceGroupClusterAlertConf.DataPointDescription
			properties["data_point_id"] = deviceGroupClusterAlertConf.DataPointID
			properties["data_point_name"] = deviceGroupClusterAlertConf.DataPointName
			properties["data_source_display_name"] = deviceGroupClusterAlertConf.DataSourceDisplayName
			properties["data_source_id"] = deviceGroupClusterAlertConf.DataSourceID
			properties["device_group_id"] = deviceGroupClusterAlertConf.DeviceGroupID
			properties["disable_alerting"] = deviceGroupClusterAlertConf.DisableAlerting
			properties["id"] = deviceGroupClusterAlertConf.ID
			properties["min_alert_level"] = deviceGroupClusterAlertConf.MinAlertLevel
			properties["suppress_ind_alert"] = deviceGroupClusterAlertConf.SuppressIndAlert
			properties["threshold_type"] = deviceGroupClusterAlertConf.ThresholdType
			d = append(d, &properties)
		}
	}
	return
}

func DeviceGroupClusterAlertConfModel(d *schema.ResourceData) *models.DeviceGroupClusterAlertConf {
	alertExpr := utils.ResourceValue[string](d, "alert_expr")
	countBy := utils.ResourceValue[string](d, "count_by")
	dataPointID := int32(utils.ResourceValue[int](d, "data_point_id"))
	dataSourceDisplayName := utils.ResourceValue[string](d, "data_source_display_name")
	dataSourceID := int32(utils.ResourceValue[int](d, "data_source_id"))
	deviceGroupID := int32(utils.ResourceValue[int](d, "device_group_id"))
	disableAlerting := utils.ResourceValue[bool](d, "disable_alerting")
	id := utils.ParseIntOrZero(utils.ResourceValue[string](d, "id"))
	minAlertLevel := int32(utils.ResourceValue[int](d, "min_alert_level"))
	suppressIndAlert := utils.ResourceValue[bool](d, "suppress_ind_alert")
	thresholdType := utils.ResourceValue[string](d, "threshold_type")
	
	return &models.DeviceGroupClusterAlertConf {
		AlertExpr: alertExpr,
		CountBy: countBy,
		DataPointID: dataPointID,
		DataSourceDisplayName: dataSourceDisplayName,
		DataSourceID: dataSourceID,
		DeviceGroupID: deviceGroupID,
		DisableAlerting: disableAlerting,
		ID: int32(id),
		MinAlertLevel: minAlertLevel,
		SuppressIndAlert: suppressIndAlert,
		ThresholdType: thresholdType,
	}
}
func GetDeviceGroupClusterAlertConfPropertyFields() (t []string) {
	return []string{
		"alert_expr",
		"count_by",
		"data_point_id",
		"data_source_display_name",
		"data_source_id",
		"device_group_id",
		"disable_alerting",
		"id",
		"min_alert_level",
		"suppress_ind_alert",
		"threshold_type",
	}
}