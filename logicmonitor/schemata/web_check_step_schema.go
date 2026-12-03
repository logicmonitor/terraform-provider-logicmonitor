package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func WebCheckStepSchema() map[string]*schema.Schema {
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
			Required: true,
		},
		
	}
}

func SetWebCheckStepSubResourceData(m []*models.WebCheckStep) (d []*map[string]interface{}) {
	for _, webCheckStep := range m {
		if webCheckStep != nil {
			properties := make(map[string]interface{})
			properties["http_body"] = webCheckStep.HTTPBody
			properties["http_headers"] = webCheckStep.HTTPHeaders
			properties["http_method"] = webCheckStep.HTTPMethod
			properties["http_version"] = webCheckStep.HTTPVersion
			properties["auth"] = SetAuthenticationSubResourceData([]*models.Authentication{webCheckStep.Auth})
			properties["description"] = webCheckStep.Description
			properties["enable"] = webCheckStep.Enable
			properties["follow_redirection"] = webCheckStep.FollowRedirection
			properties["fullpage_load"] = webCheckStep.FullpageLoad
			properties["invert_match"] = webCheckStep.InvertMatch
			properties["keyword"] = webCheckStep.Keyword
			properties["label"] = webCheckStep.Label
			properties["match_type"] = webCheckStep.MatchType
			properties["name"] = webCheckStep.Name
			properties["path"] = webCheckStep.Path
			properties["post_data_edit_type"] = webCheckStep.PostDataEditType
			properties["req_script"] = webCheckStep.ReqScript
			properties["req_type"] = webCheckStep.ReqType
			properties["require_auth"] = webCheckStep.RequireAuth
			properties["resp_script"] = webCheckStep.RespScript
			properties["resp_type"] = webCheckStep.RespType
			properties["schema"] = webCheckStep.Schema
			properties["status_code"] = webCheckStep.StatusCode
			properties["timeout"] = webCheckStep.Timeout
			properties["type"] = webCheckStep.Type
			properties["url"] = webCheckStep.URL
			properties["use_default_root"] = webCheckStep.UseDefaultRoot
			d = append(d, &properties)
		}
	}
	return
}

func WebCheckStepModel(d map[string]interface{}) *models.WebCheckStep {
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
	
	return &models.WebCheckStep {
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
		UseDefaultRoot: &useDefaultRoot,
	}
}

func GetWebCheckStepPropertyFields() (t []string) {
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