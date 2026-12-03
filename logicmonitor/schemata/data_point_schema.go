package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataPointSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"ad_adv_setting_enabled": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"alert_body": {
			Type: schema.TypeString,
			Optional: true,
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
		
		"critical_ad_adv_setting": {
			Type: schema.TypeString,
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
		
		"enable_anomaly_alert_suppression": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"error_ad_adv_setting": {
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
		
		"origin_id": {
			Type: schema.TypeString,
			Optional: true,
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
		
	}
}

func SetDataPointSubResourceData(m []*models.DataPoint) (d []*map[string]interface{}) {
	for _, dataPoint := range m {
		if dataPoint != nil {
			properties := make(map[string]interface{})
			properties["ad_adv_setting_enabled"] = dataPoint.AdAdvSettingEnabled
			properties["alert_body"] = dataPoint.AlertBody
			properties["alert_clear_transition_interval"] = dataPoint.AlertClearTransitionInterval
			properties["alert_expr"] = dataPoint.AlertExpr
			properties["alert_expr_note"] = dataPoint.AlertExprNote
			properties["alert_for_no_data"] = dataPoint.AlertForNoData
			properties["alert_subject"] = dataPoint.AlertSubject
			properties["alert_transition_interval"] = dataPoint.AlertTransitionInterval
			properties["critical_ad_adv_setting"] = dataPoint.CriticalAdAdvSetting
			properties["data_type"] = dataPoint.DataType
			properties["description"] = dataPoint.Description
			properties["enable_anomaly_alert_suppression"] = dataPoint.EnableAnomalyAlertSuppression
			properties["error_ad_adv_setting"] = dataPoint.ErrorAdAdvSetting
			properties["max_digits"] = dataPoint.MaxDigits
			properties["max_value"] = dataPoint.MaxValue
			properties["min_value"] = dataPoint.MinValue
			properties["name"] = dataPoint.Name
			properties["origin_id"] = dataPoint.OriginID
			properties["post_processor_method"] = dataPoint.PostProcessorMethod
			properties["post_processor_param"] = dataPoint.PostProcessorParam
			properties["raw_data_field_name"] = dataPoint.RawDataFieldName
			properties["type"] = dataPoint.Type
			properties["user_param1"] = dataPoint.UserParam1
			properties["user_param2"] = dataPoint.UserParam2
			properties["user_param3"] = dataPoint.UserParam3
			properties["warn_ad_adv_setting"] = dataPoint.WarnAdAdvSetting
			d = append(d, &properties)
		}
	}
	return
}

func DataPointModel(d map[string]interface{}) *models.DataPoint {
	// assume that the incoming map only contains the relevant resource data
	adAdvSettingEnabled := utils.BoolFromMap(d, "ad_adv_setting_enabled")
	alertBody := utils.StringFromMap(d, "alert_body")
	alertClearTransitionInterval := int32(utils.IntFromMap(d, "alert_clear_transition_interval"))
	alertExpr := utils.StringFromMap(d, "alert_expr")
	alertExprNote := utils.StringFromMap(d, "alert_expr_note")
	alertForNoData := int32(utils.IntFromMap(d, "alert_for_no_data"))
	alertSubject := utils.StringFromMap(d, "alert_subject")
	alertTransitionInterval := int32(utils.IntFromMap(d, "alert_transition_interval"))
	criticalAdAdvSetting := utils.StringFromMap(d, "critical_ad_adv_setting")
	dataType := int32(utils.IntFromMap(d, "data_type"))
	description := utils.StringFromMap(d, "description")
	enableAnomalyAlertSuppression := utils.StringFromMap(d, "enable_anomaly_alert_suppression")
	errorAdAdvSetting := utils.StringFromMap(d, "error_ad_adv_setting")
	maxDigits := int32(utils.IntFromMap(d, "max_digits"))
	maxValue := utils.StringFromMap(d, "max_value")
	minValue := utils.StringFromMap(d, "min_value")
	name := utils.StringFromMap(d, "name")
	originID := utils.StringFromMap(d, "origin_id")
	postProcessorMethod := utils.StringFromMap(d, "post_processor_method")
	postProcessorParam := utils.StringFromMap(d, "post_processor_param")
	rawDataFieldName := utils.StringFromMap(d, "raw_data_field_name")
	typeVar := int32(utils.IntFromMap(d, "type"))
	userParam1 := utils.StringFromMap(d, "user_param1")
	userParam2 := utils.StringFromMap(d, "user_param2")
	userParam3 := utils.StringFromMap(d, "user_param3")
	warnAdAdvSetting := utils.StringFromMap(d, "warn_ad_adv_setting")
	
	return &models.DataPoint {
		AdAdvSettingEnabled: adAdvSettingEnabled,
		AlertBody: alertBody,
		AlertClearTransitionInterval: alertClearTransitionInterval,
		AlertExpr: alertExpr,
		AlertExprNote: alertExprNote,
		AlertForNoData: alertForNoData,
		AlertSubject: alertSubject,
		AlertTransitionInterval: alertTransitionInterval,
		CriticalAdAdvSetting: criticalAdAdvSetting,
		DataType: dataType,
		Description: description,
		EnableAnomalyAlertSuppression: enableAnomalyAlertSuppression,
		ErrorAdAdvSetting: errorAdAdvSetting,
		MaxDigits: maxDigits,
		MaxValue: maxValue,
		MinValue: minValue,
		Name: &name,
		OriginID: originID,
		PostProcessorMethod: postProcessorMethod,
		PostProcessorParam: postProcessorParam,
		RawDataFieldName: rawDataFieldName,
		Type: typeVar,
		UserParam1: userParam1,
		UserParam2: userParam2,
		UserParam3: userParam3,
		WarnAdAdvSetting: warnAdAdvSetting,
	}
}

func GetDataPointPropertyFields() (t []string) {
	return []string{
		"ad_adv_setting_enabled",
		"alert_body",
		"alert_clear_transition_interval",
		"alert_expr",
		"alert_expr_note",
		"alert_for_no_data",
		"alert_subject",
		"alert_transition_interval",
		"critical_ad_adv_setting",
		"data_type",
		"description",
		"enable_anomaly_alert_suppression",
		"error_ad_adv_setting",
		"max_digits",
		"max_value",
		"min_value",
		"name",
		"origin_id",
		"post_processor_method",
		"post_processor_param",
		"raw_data_field_name",
		"type",
		"user_param1",
		"user_param2",
		"user_param3",
		"warn_ad_adv_setting",
	}
}