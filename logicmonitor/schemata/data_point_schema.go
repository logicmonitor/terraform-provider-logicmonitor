package schemata

import (
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataPointSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"alert_body": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"user_param1": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"user_param2": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"user_param3": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"warn_ad_adv_setting": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"error_ad_adv_setting": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"critical_ad_adv_setting": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"enable_anomaly_alert_suppression": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"ad_adv_setting_enabled": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"status_display_names": {
			Type: schema.TypeList, //GoType: []*DataPointStatusDisplayName
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"status_display_name": {Type: schema.TypeString, Required: true},
					"operator":            {Type: schema.TypeString, Required: true},
					"metric_value":        {Type: schema.TypeString, Required: true},
				},
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
			Computed: true,
		},
		
		"alert_clear_transition_interval": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"alert_expr": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"alert_expr_note": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"alert_for_no_data": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"alert_subject": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"alert_transition_interval": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"data_type": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"max_digits": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"max_value": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"min_value": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"post_processor_method": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"post_processor_param": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"raw_data_field_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"type": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
	}
}

func SetDataPointSubResourceData(m []*models.DataPoint) (d []*map[string]interface{}) {
	for _, dataPoint := range m {
		if dataPoint != nil {
			properties := make(map[string]interface{})
			properties["alert_body"] = dataPoint.AlertBody
			properties["alert_clear_transition_interval"] = dataPoint.AlertClearTransitionInterval
			properties["alert_expr"] = dataPoint.AlertExpr
			properties["alert_expr_note"] = dataPoint.AlertExprNote
			properties["alert_for_no_data"] = dataPoint.AlertForNoData
			properties["alert_subject"] = dataPoint.AlertSubject
			properties["alert_transition_interval"] = dataPoint.AlertTransitionInterval
			properties["data_type"] = dataPoint.DataType
			properties["description"] = dataPoint.Description
			properties["max_digits"] = dataPoint.MaxDigits
			properties["max_value"] = dataPoint.MaxValue
			properties["min_value"] = dataPoint.MinValue
			properties["name"] = dataPoint.Name
			properties["post_processor_method"] = dataPoint.PostProcessorMethod
			properties["post_processor_param"] = dataPoint.PostProcessorParam
			properties["raw_data_field_name"] = dataPoint.RawDataFieldName
			properties["type"] = dataPoint.Type
			properties["user_param1"] = dataPoint.UserParam1
			properties["user_param2"] = dataPoint.UserParam2
			properties["user_param3"] = dataPoint.UserParam3
			properties["warn_ad_adv_setting"] = dataPoint.WarnAdAdvSetting
			properties["error_ad_adv_setting"] = dataPoint.ErrorAdAdvSetting
			properties["critical_ad_adv_setting"] = dataPoint.CriticalAdAdvSetting
			properties["enable_anomaly_alert_suppression"] = dataPoint.EnableAnomalyAlertSuppression
			properties["ad_adv_setting_enabled"] = dataPoint.AdAdvSettingEnabled
			statusDisplayNames := []interface{}{}
			for _, s := range dataPoint.StatusDisplayNames {
				statusDisplayNames = append(statusDisplayNames, map[string]interface{}{
					"status_display_name": s.StatusDisplayName,
					"operator":            s.Operator,
					"metric_value":        s.MetricValue,
				})
			}
			properties["status_display_names"] = statusDisplayNames
			d = append(d, &properties)
		}
	}
	return
}

func DataPointModel(d map[string]interface{}) *models.DataPoint {
	// assume that the incoming map only contains the relevant resource data
	alertBody := d["alert_body"].(string)
	alertClearTransitionInterval := int32(d["alert_clear_transition_interval"].(int))
	alertExpr := d["alert_expr"].(string)
	alertExprNote := d["alert_expr_note"].(string)
	alertForNoData := int32(d["alert_for_no_data"].(int))
	alertSubject := d["alert_subject"].(string)
	alertTransitionInterval := int32(d["alert_transition_interval"].(int))
	dataType := int32(d["data_type"].(int))
	description := d["description"].(string)
	maxDigits := int32(d["max_digits"].(int))
	maxValue := d["max_value"].(string)
	minValue := d["min_value"].(string)
	name := d["name"].(string)
	postProcessorMethod := d["post_processor_method"].(string)
	postProcessorParam := d["post_processor_param"].(string)
	rawDataFieldName := d["raw_data_field_name"].(string)
	typeVar := int32(d["type"].(int))
	userParam1 := d["user_param1"].(string)
	userParam2 := d["user_param2"].(string)
	userParam3 := d["user_param3"].(string)
	warnAdAdvSetting := d["warn_ad_adv_setting"].(string)
	errorAdAdvSetting := d["error_ad_adv_setting"].(string)
	criticalAdAdvSetting := d["critical_ad_adv_setting"].(string)
	enableAnomalyAlertSuppression := d["enable_anomaly_alert_suppression"].(string)
	adAdvSettingEnabled := d["ad_adv_setting_enabled"].(bool)
	statusDisplayNames := []*models.DataPointStatusDisplayName{}
	for _, v := range d["status_display_names"].([]interface{}) {
		if s, ok := v.(map[string]interface{}); ok {
			statusDisplayNames = append(statusDisplayNames, &models.DataPointStatusDisplayName{
				StatusDisplayName: s["status_display_name"].(string),
				Operator:          s["operator"].(string),
				MetricValue:       s["metric_value"].(string),
			})
		}
	}
	
	return &models.DataPoint {
		AlertBody: alertBody,
		AlertClearTransitionInterval: alertClearTransitionInterval,
		AlertExpr: alertExpr,
		AlertExprNote: alertExprNote,
		AlertForNoData: alertForNoData,
		AlertSubject: alertSubject,
		AlertTransitionInterval: alertTransitionInterval,
		DataType: dataType,
		Description: description,
		MaxDigits: maxDigits,
		MaxValue: maxValue,
		MinValue: minValue,
		Name: &name,
		PostProcessorMethod: postProcessorMethod,
		PostProcessorParam: postProcessorParam,
		RawDataFieldName: rawDataFieldName,
		Type: typeVar,
		UserParam1: userParam1,
		UserParam2: userParam2,
		UserParam3: userParam3,
		WarnAdAdvSetting: warnAdAdvSetting,
		ErrorAdAdvSetting: errorAdAdvSetting,
		CriticalAdAdvSetting: criticalAdAdvSetting,
		EnableAnomalyAlertSuppression: enableAnomalyAlertSuppression,
		AdAdvSettingEnabled: adAdvSettingEnabled,
		StatusDisplayNames: statusDisplayNames,
	}
}

func GetDataPointPropertyFields() (t []string) {
	return []string{
		"alert_body",
		"alert_clear_transition_interval",
		"alert_expr",
		"alert_expr_note",
		"alert_for_no_data",
		"alert_subject",
		"alert_transition_interval",
		"data_type",
		"description",
		"max_digits",
		"max_value",
		"min_value",
		"name",
		"post_processor_method",
		"post_processor_param",
		"raw_data_field_name",
		"type",
		"user_param1",
		"user_param2",
		"user_param3",
		"warn_ad_adv_setting",
		"error_ad_adv_setting",
		"critical_ad_adv_setting",
		"enable_anomaly_alert_suppression",
		"ad_adv_setting_enabled",
		"status_display_names",
	}
}