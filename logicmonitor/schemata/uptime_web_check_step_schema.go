package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func UptimeWebCheckStepSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"http_body": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"http_headers": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"http_method": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"http_version": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"auth": {
			Type: schema.TypeList, //GoType: Authentication 
            Elem: &schema.Resource{
				Schema: AuthenticationSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"enable": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"follow_redirection": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"fullpage_load": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"invert_match": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"keyword": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"label": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"match_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"path": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"post_data_edit_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"req_script": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"req_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"require_auth": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"resp_script": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"resp_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"schema": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"status_code": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"timeout": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"url": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"use_default_root": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
	}
}

func SetUptimeWebCheckStepSubResourceData(m []*models.UptimeWebCheckStep) (d []*map[string]interface{}) {
	for _, uptimeWebCheckStep := range m {
		if uptimeWebCheckStep != nil {
			properties := make(map[string]interface{})
			properties["http_body"] = uptimeWebCheckStep.HTTPBody
			properties["http_headers"] = uptimeWebCheckStep.HTTPHeaders
			properties["http_method"] = uptimeWebCheckStep.HTTPMethod
			properties["http_version"] = uptimeWebCheckStep.HTTPVersion
			properties["auth"] = SetAuthenticationSubResourceData([]*models.Authentication{uptimeWebCheckStep.Auth})
			properties["description"] = uptimeWebCheckStep.Description
			properties["enable"] = uptimeWebCheckStep.Enable
			properties["follow_redirection"] = uptimeWebCheckStep.FollowRedirection
			properties["fullpage_load"] = uptimeWebCheckStep.FullpageLoad
			properties["invert_match"] = uptimeWebCheckStep.InvertMatch
			properties["keyword"] = uptimeWebCheckStep.Keyword
			properties["label"] = uptimeWebCheckStep.Label
			properties["match_type"] = uptimeWebCheckStep.MatchType
			properties["name"] = uptimeWebCheckStep.Name
			properties["path"] = uptimeWebCheckStep.Path
			properties["post_data_edit_type"] = uptimeWebCheckStep.PostDataEditType
			properties["req_script"] = uptimeWebCheckStep.ReqScript
			properties["req_type"] = uptimeWebCheckStep.ReqType
			properties["require_auth"] = uptimeWebCheckStep.RequireAuth
			properties["resp_script"] = uptimeWebCheckStep.RespScript
			properties["resp_type"] = uptimeWebCheckStep.RespType
			properties["schema"] = uptimeWebCheckStep.Schema
			properties["status_code"] = uptimeWebCheckStep.StatusCode
			properties["timeout"] = uptimeWebCheckStep.Timeout
			properties["type"] = uptimeWebCheckStep.Type
			properties["url"] = uptimeWebCheckStep.URL
			properties["use_default_root"] = uptimeWebCheckStep.UseDefaultRoot
			d = append(d, &properties)
		}
	}
	return
}

func UptimeWebCheckStepModel(d map[string]interface{}) *models.UptimeWebCheckStep {
	// assume that the incoming map only contains the relevant resource data
	hTTPBody := utils.StringFromMap(d, "http_body")
	hTTPHeaders := utils.StringFromMap(d, "http_headers")
	hTTPMethod := utils.StringFromMap(d, "http_method")
	hTTPVersion := utils.StringFromMap(d, "http_version")
	var auth *models.Authentication = nil
	authList := utils.InterfaceSliceFromValue(d["auth"])
	if len(authList) > 0 { // len(nil) = 0
		auth = AuthenticationModel(utils.MapFromValue(authList[0]))
	}
	description := utils.StringFromMap(d, "description")
	enable := utils.BoolFromMap(d, "enable")
	followRedirection := utils.BoolFromMap(d, "follow_redirection")
	fullpageLoad := utils.BoolFromMap(d, "fullpage_load")
	invertMatch := utils.BoolFromMap(d, "invert_match")
	keyword := utils.StringFromMap(d, "keyword")
	label := utils.StringFromMap(d, "label")
	matchType := utils.StringFromMap(d, "match_type")
	name := utils.StringFromMap(d, "name")
	path := utils.StringFromMap(d, "path")
	postDataEditType := utils.StringFromMap(d, "post_data_edit_type")
	reqScript := utils.StringFromMap(d, "req_script")
	reqType := utils.StringFromMap(d, "req_type")
	requireAuth := utils.BoolFromMap(d, "require_auth")
	respScript := utils.StringFromMap(d, "resp_script")
	respType := utils.StringFromMap(d, "resp_type")
	schema := utils.StringFromMap(d, "schema")
	statusCode := utils.StringFromMap(d, "status_code")
	timeout := int32(utils.IntFromMap(d, "timeout"))
	typeVar := utils.StringFromMap(d, "type")
	url := utils.StringFromMap(d, "url")
	useDefaultRoot := utils.BoolFromMap(d, "use_default_root")
	
	return &models.UptimeWebCheckStep {
		HTTPBody: hTTPBody,
		HTTPHeaders: hTTPHeaders,
		HTTPMethod: hTTPMethod,
		HTTPVersion: hTTPVersion,
		Auth: auth,
		Description: description,
		Enable: enable,
		FollowRedirection: followRedirection,
		FullpageLoad: fullpageLoad,
		InvertMatch: invertMatch,
		Keyword: keyword,
		Label: label,
		MatchType: matchType,
		Name: name,
		Path: path,
		PostDataEditType: postDataEditType,
		ReqScript: reqScript,
		ReqType: reqType,
		RequireAuth: requireAuth,
		RespScript: respScript,
		RespType: respType,
		Schema: schema,
		StatusCode: statusCode,
		Timeout: timeout,
		Type: typeVar,
		URL: url,
		UseDefaultRoot: useDefaultRoot,
	}
}

func GetUptimeWebCheckStepPropertyFields() (t []string) {
	return []string{
		"http_body",
		"http_headers",
		"http_method",
		"http_version",
		"auth",
		"description",
		"enable",
		"follow_redirection",
		"fullpage_load",
		"invert_match",
		"keyword",
		"label",
		"match_type",
		"name",
		"path",
		"post_data_edit_type",
		"req_script",
		"req_type",
		"require_auth",
		"resp_script",
		"resp_type",
		"schema",
		"status_code",
		"timeout",
		"type",
		"url",
		"use_default_root",
	}
}