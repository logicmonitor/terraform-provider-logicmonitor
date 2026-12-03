package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func CloudAccountSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"account_id": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"assumed_role_arn": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"billing_bucket_name": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"billing_path_prefix": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"client_id": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"collector_description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"collector_id": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"country": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"external_id": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"private_key": {
			Type: schema.TypeString,
			Optional: true,
			Sensitive: true,
			DiffSuppressFunc: utils.SuppressSensitiveIfRedactedOrEmpty,
			DiffSuppressOnRefresh: true,
		},
		
		"project_id": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"schedule": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"secret_key": {
			Type: schema.TypeString,
			Optional: true,
			Sensitive: true,
			DiffSuppressFunc: utils.SuppressSensitiveIfRedactedOrEmpty,
			DiffSuppressOnRefresh: true,
		},
		
		"service_account_key": {
			Type: schema.TypeString,
			Optional: true,
			Sensitive: true,
			DiffSuppressFunc: utils.SuppressSensitiveIfRedactedOrEmpty,
			DiffSuppressOnRefresh: true,
		},
		
		"subscription_ids": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"tenancy_id": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"tenant_id": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"type": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"user_id": {
			Type: schema.TypeString,
			Optional: true,
		},
		
	}
}

func SetCloudAccountSubResourceData(m []*models.CloudAccount) (d []*map[string]interface{}) {
	for _, cloudAccount := range m {
		if cloudAccount != nil {
			properties := make(map[string]interface{})
			properties["account_id"] = cloudAccount.AccountID
			properties["assumed_role_arn"] = cloudAccount.AssumedRoleArn
			properties["billing_bucket_name"] = cloudAccount.BillingBucketName
			properties["billing_path_prefix"] = cloudAccount.BillingPathPrefix
			properties["client_id"] = cloudAccount.ClientID
			properties["collector_description"] = cloudAccount.CollectorDescription
			properties["collector_id"] = cloudAccount.CollectorID
			properties["country"] = cloudAccount.Country
			properties["external_id"] = cloudAccount.ExternalID
			properties["private_key"] = cloudAccount.PrivateKey
			properties["project_id"] = cloudAccount.ProjectID
			properties["schedule"] = cloudAccount.Schedule
			properties["secret_key"] = cloudAccount.SecretKey
			properties["service_account_key"] = cloudAccount.ServiceAccountKey
			properties["subscription_ids"] = cloudAccount.SubscriptionIds
			properties["tenancy_id"] = cloudAccount.TenancyID
			properties["tenant_id"] = cloudAccount.TenantID
			properties["type"] = cloudAccount.Type
			properties["user_id"] = cloudAccount.UserID
			d = append(d, &properties)
		}
	}
	return
}

func CloudAccountModel(d map[string]interface{}) *models.CloudAccount {
	// assume that the incoming map only contains the relevant resource data
	accountID := utils.StringFromMap(d, "account_id")
	assumedRoleArn := utils.StringFromMap(d, "assumed_role_arn")
	clientID := utils.StringFromMap(d, "client_id")
	collectorDescription := utils.StringFromMap(d, "collector_description")
	country := utils.StringFromMap(d, "country")
	externalID := utils.StringFromMap(d, "external_id")
	privateKey := utils.StringFromMap(d, "private_key")
	projectID := utils.StringFromMap(d, "project_id")
	schedule := utils.StringFromMap(d, "schedule")
	secretKey := utils.StringFromMap(d, "secret_key")
	serviceAccountKey := utils.StringFromMap(d, "service_account_key")
	subscriptionIds := utils.StringFromMap(d, "subscription_ids")
	tenancyID := utils.StringFromMap(d, "tenancy_id")
	tenantID := utils.StringFromMap(d, "tenant_id")
	userID := utils.StringFromMap(d, "user_id")
	
	return &models.CloudAccount {
		AccountID: accountID,
		AssumedRoleArn: assumedRoleArn,
		ClientID: clientID,
		CollectorDescription: collectorDescription,
		Country: country,
		ExternalID: externalID,
		PrivateKey: privateKey,
		ProjectID: projectID,
		Schedule: schedule,
		SecretKey: secretKey,
		ServiceAccountKey: serviceAccountKey,
		SubscriptionIds: subscriptionIds,
		TenancyID: tenancyID,
		TenantID: tenantID,
		UserID: userID,
	}
}

func GetCloudAccountPropertyFields() (t []string) {
	return []string{
		"account_id",
		"assumed_role_arn",
		"client_id",
		"collector_description",
		"country",
		"external_id",
		"private_key",
		"project_id",
		"schedule",
		"secret_key",
		"service_account_key",
		"subscription_ids",
		"tenancy_id",
		"tenant_id",
		"user_id",
	}
}