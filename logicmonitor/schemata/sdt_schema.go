package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"github.com/go-openapi/strfmt"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func SdtSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"admin": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"batch_job_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"collector_description": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"collector_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"comment": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_source_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"data_source_instance_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"data_source_instance_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_source_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"default_value": {
			Type: schema.TypeString, //GoType: strfmt.DateTime
			Optional: true,
		},
		
		"device_batch_job_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_data_source_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_data_source_instance_group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_data_source_instance_group_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"device_display_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"device_event_source_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_group_full_path": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"device_group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"duration": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"end_date_time": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"end_date_time_on_local": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"end_hour": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"end_minute": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"event_source_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"hour": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"is_effective": {
			Type: schema.TypeBool,
			Computed: true,
		},
		
		"minute": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"month_day": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"sdt_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"start_date_time": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"start_date_time_on_local": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"timezone": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"type": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"week_day": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"week_of_month": {
			Type: schema.TypeString,
			Optional: true,
		},
		
	}
}


// Schema mapping representing the resource's respective datasource object defined in Terraform configuration
// Only difference between this and SdtSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceSdtSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"admin": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"batch_job_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"collector_description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"collector_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"comment": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_source_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"data_source_instance_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"data_source_instance_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_source_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"default_value": {
			Type: schema.TypeString, //GoType: strfmt.DateTime
			Optional: true,
		},
		
		"device_batch_job_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_data_source_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_data_source_instance_group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_data_source_instance_group_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"device_display_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"device_event_source_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_group_full_path": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"device_group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"device_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"duration": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"end_date_time": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"end_date_time_on_local": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"end_hour": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"end_minute": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"event_source_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"hour": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeInt,
			Computed: true,
			Optional: true,
		},
		
		"is_effective": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"minute": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"month_day": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"sdt_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"start_date_time": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"start_date_time_on_local": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"timezone": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"week_day": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"week_of_month": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"filter": {
			Type:     schema.TypeString,
            Optional: true,
		},
	}
}

// DataSourceSdtListSchema is the schema of the plural "logicmonitor_sdts" data source.
// "items" holds one read-only entry per Sdt matching "filter", with the same attributes as DataSourceSdtSchema().
func DataSourceSdtListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceSdtSchema()
	delete(itemSchema, "filter")
	// models.Sdt.ID is a string, and a mistyped element makes d.Set reject the whole "items" list.
	itemSchema["id"] = &schema.Schema{Type: schema.TypeString}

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

// DataSourceSdtAPIFieldNames maps each attribute of the plural
// "logicmonitor_sdts" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceSdtAPIFieldNames() map[string]string {
	return map[string]string{
		"admin": "admin",
		"batch_job_name": "batchJobName",
		"collector_description": "collectorDescription",
		"collector_id": "collectorId",
		"comment": "comment",
		"data_source_id": "dataSourceId",
		"data_source_instance_id": "dataSourceInstanceId",
		"data_source_instance_name": "dataSourceInstanceName",
		"data_source_name": "dataSourceName",
		"default_value": "defaultValue",
		"device_batch_job_id": "deviceBatchJobId",
		"device_data_source_id": "deviceDataSourceId",
		"device_data_source_instance_group_id": "deviceDataSourceInstanceGroupId",
		"device_data_source_instance_group_name": "deviceDataSourceInstanceGroupName",
		"device_display_name": "deviceDisplayName",
		"device_event_source_id": "deviceEventSourceId",
		"device_group_full_path": "deviceGroupFullPath",
		"device_group_id": "deviceGroupId",
		"device_id": "deviceId",
		"duration": "duration",
		"end_date_time": "endDateTime",
		"end_date_time_on_local": "endDateTimeOnLocal",
		"end_hour": "endHour",
		"end_minute": "endMinute",
		"event_source_name": "eventSourceName",
		"hour": "hour",
		"id": "id",
		"is_effective": "isEffective",
		"minute": "minute",
		"month_day": "monthDay",
		"sdt_type": "sdtType",
		"start_date_time": "startDateTime",
		"start_date_time_on_local": "startDateTimeOnLocal",
		"timezone": "timezone",
		"type": "type",
		"week_day": "weekDay",
		"week_of_month": "weekOfMonth",
	}
}

func SetSdtResourceData(d *schema.ResourceData, m *models.Sdt) {
	d.Set("admin", m.Admin)
	d.Set("batch_job_name", m.BatchJobName)
	d.Set("collector_description", m.CollectorDescription)
	d.Set("collector_id", m.CollectorID)
	d.Set("comment", m.Comment)
	d.Set("data_source_id", m.DataSourceID)
	d.Set("data_source_instance_id", m.DataSourceInstanceID)
	d.Set("data_source_instance_name", m.DataSourceInstanceName)
	d.Set("data_source_name", m.DataSourceName)
	d.Set("default_value", m.DefaultValue.String())
	d.Set("device_batch_job_id", m.DeviceBatchJobID)
	d.Set("device_data_source_id", m.DeviceDataSourceID)
	d.Set("device_data_source_instance_group_id", m.DeviceDataSourceInstanceGroupID)
	d.Set("device_data_source_instance_group_name", m.DeviceDataSourceInstanceGroupName)
	d.Set("device_display_name", m.DeviceDisplayName)
	d.Set("device_event_source_id", m.DeviceEventSourceID)
	d.Set("device_group_full_path", m.DeviceGroupFullPath)
	d.Set("device_group_id", m.DeviceGroupID)
	d.Set("device_id", m.DeviceID)
	d.Set("duration", m.Duration)
	d.Set("end_date_time", m.EndDateTime)
	d.Set("end_date_time_on_local", m.EndDateTimeOnLocal)
	d.Set("end_hour", m.EndHour)
	d.Set("end_minute", m.EndMinute)
	d.Set("event_source_name", m.EventSourceName)
	d.Set("hour", m.Hour)
	d.Set("id", m.ID)
	d.Set("is_effective", m.IsEffective)
	d.Set("minute", m.Minute)
	d.Set("month_day", m.MonthDay)
	d.Set("sdt_type", m.SdtType)
	d.Set("start_date_time", m.StartDateTime)
	d.Set("start_date_time_on_local", m.StartDateTimeOnLocal)
	d.Set("timezone", m.Timezone)
	d.Set("type", m.Type)
	d.Set("week_day", m.WeekDay)
	d.Set("week_of_month", m.WeekOfMonth)
}

func SetSdtSubResourceData(m []*models.Sdt) (d []*map[string]interface{}) {
	for _, sdt := range m {
		if sdt != nil {
			properties := make(map[string]interface{})
			properties["admin"] = sdt.Admin
			properties["batch_job_name"] = sdt.BatchJobName
			properties["collector_description"] = sdt.CollectorDescription
			properties["collector_id"] = sdt.CollectorID
			properties["comment"] = sdt.Comment
			properties["data_source_id"] = sdt.DataSourceID
			properties["data_source_instance_id"] = sdt.DataSourceInstanceID
			properties["data_source_instance_name"] = sdt.DataSourceInstanceName
			properties["data_source_name"] = sdt.DataSourceName
			properties["default_value"] = sdt.DefaultValue.String()
			properties["device_batch_job_id"] = sdt.DeviceBatchJobID
			properties["device_data_source_id"] = sdt.DeviceDataSourceID
			properties["device_data_source_instance_group_id"] = sdt.DeviceDataSourceInstanceGroupID
			properties["device_data_source_instance_group_name"] = sdt.DeviceDataSourceInstanceGroupName
			properties["device_display_name"] = sdt.DeviceDisplayName
			properties["device_event_source_id"] = sdt.DeviceEventSourceID
			properties["device_group_full_path"] = sdt.DeviceGroupFullPath
			properties["device_group_id"] = sdt.DeviceGroupID
			properties["device_id"] = sdt.DeviceID
			properties["duration"] = sdt.Duration
			properties["end_date_time"] = sdt.EndDateTime
			properties["end_date_time_on_local"] = sdt.EndDateTimeOnLocal
			properties["end_hour"] = sdt.EndHour
			properties["end_minute"] = sdt.EndMinute
			properties["event_source_name"] = sdt.EventSourceName
			properties["hour"] = sdt.Hour
			properties["id"] = sdt.ID
			properties["is_effective"] = sdt.IsEffective
			properties["minute"] = sdt.Minute
			properties["month_day"] = sdt.MonthDay
			properties["sdt_type"] = sdt.SdtType
			properties["start_date_time"] = sdt.StartDateTime
			properties["start_date_time_on_local"] = sdt.StartDateTimeOnLocal
			properties["timezone"] = sdt.Timezone
			properties["type"] = sdt.Type
			properties["week_day"] = sdt.WeekDay
			properties["week_of_month"] = sdt.WeekOfMonth
			d = append(d, &properties)
		}
	}
	return
}

func SdtModel(d *schema.ResourceData) *models.Sdt {
	batchJobName := utils.ResourceValue[string](d, "batch_job_name")
	collectorID := int32(utils.ResourceValue[int](d, "collector_id"))
	comment := utils.ResourceValue[string](d, "comment")
	dataSourceID := int32(utils.ResourceValue[int](d, "data_source_id"))
	dataSourceInstanceID := int32(utils.ResourceValue[int](d, "data_source_instance_id"))
	dataSourceInstanceName := utils.ResourceValue[string](d, "data_source_instance_name")
	dataSourceName := utils.ResourceValue[string](d, "data_source_name")
	defaultValueStr := utils.ResourceValue[string](d, "default_value")
	defaultValue, _ := strfmt.ParseDateTime(defaultValueStr)
	deviceBatchJobID := int32(utils.ResourceValue[int](d, "device_batch_job_id"))
	deviceDataSourceID := int32(utils.ResourceValue[int](d, "device_data_source_id"))
	deviceDataSourceInstanceGroupID := int32(utils.ResourceValue[int](d, "device_data_source_instance_group_id"))
	deviceDataSourceInstanceGroupName := utils.ResourceValue[string](d, "device_data_source_instance_group_name")
	deviceDisplayName := utils.ResourceValue[string](d, "device_display_name")
	deviceEventSourceID := int32(utils.ResourceValue[int](d, "device_event_source_id"))
	deviceGroupFullPath := utils.ResourceValue[string](d, "device_group_full_path")
	deviceGroupID := int32(utils.ResourceValue[int](d, "device_group_id"))
	deviceID := int32(utils.ResourceValue[int](d, "device_id"))
	duration := int32(utils.ResourceValue[int](d, "duration"))
	endDateTime := int64(utils.ResourceValue[int](d, "end_date_time"))
	endHour := int32(utils.ResourceValue[int](d, "end_hour"))
	endMinute := int32(utils.ResourceValue[int](d, "end_minute"))
	eventSourceName := utils.ResourceValue[string](d, "event_source_name")
	hour := int32(utils.ResourceValue[int](d, "hour"))
	id := utils.ResourceValue[string](d, "id")
	minute := int32(utils.ResourceValue[int](d, "minute"))
	monthDay := utils.ResourceValue[string](d, "month_day")
	sdtType := utils.ResourceValue[string](d, "sdt_type")
	startDateTime := int64(utils.ResourceValue[int](d, "start_date_time"))
	timezone := utils.ResourceValue[string](d, "timezone")
	typeVar := utils.ResourceValue[string](d, "type")
	weekDay := utils.ResourceValue[string](d, "week_day")
	weekOfMonth := utils.ResourceValue[string](d, "week_of_month")
	
	return &models.Sdt {
		BatchJobName: batchJobName,
		CollectorID: collectorID,
		Comment: comment,
		DataSourceID: dataSourceID,
		DataSourceInstanceID: dataSourceInstanceID,
		DataSourceInstanceName: dataSourceInstanceName,
		DataSourceName: dataSourceName,
		DefaultValue: defaultValue,
		DeviceBatchJobID: deviceBatchJobID,
		DeviceDataSourceID: deviceDataSourceID,
		DeviceDataSourceInstanceGroupID: deviceDataSourceInstanceGroupID,
		DeviceDataSourceInstanceGroupName: deviceDataSourceInstanceGroupName,
		DeviceDisplayName: deviceDisplayName,
		DeviceEventSourceID: deviceEventSourceID,
		DeviceGroupFullPath: deviceGroupFullPath,
		DeviceGroupID: deviceGroupID,
		DeviceID: deviceID,
		Duration: duration,
		EndDateTime: endDateTime,
		EndHour: endHour,
		EndMinute: endMinute,
		EventSourceName: eventSourceName,
		Hour: hour,
		ID: id,
		Minute: minute,
		MonthDay: monthDay,
		SdtType: sdtType,
		StartDateTime: startDateTime,
		Timezone: timezone,
		Type: &typeVar,
		WeekDay: weekDay,
		WeekOfMonth: weekOfMonth,
	}
}
func GetSdtPropertyFields() (t []string) {
	return []string{
		"batch_job_name",
		"collector_id",
		"comment",
		"data_source_id",
		"data_source_instance_id",
		"data_source_instance_name",
		"data_source_name",
		"default_value",
		"device_batch_job_id",
		"device_data_source_id",
		"device_data_source_instance_group_id",
		"device_data_source_instance_group_name",
		"device_display_name",
		"device_event_source_id",
		"device_group_full_path",
		"device_group_id",
		"device_id",
		"duration",
		"end_date_time",
		"end_hour",
		"end_minute",
		"event_source_name",
		"hour",
		"id",
		"minute",
		"month_day",
		"sdt_type",
		"start_date_time",
		"timezone",
		"type",
		"week_day",
		"week_of_month",
	}
}