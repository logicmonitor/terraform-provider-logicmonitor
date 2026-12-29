---
layout: "logicmonitor"
page_title: "LogicMonitor: logicmonitor_datasource"
sidebar_current: "docs-logicmonitor-datasources-datasource"
description: |-
  Get information on a LogicMonitor datasource resource
---

# logicmonitor_datasource

This can be used to get information on a LogicMonitor datasource resource given a filter value from argument list

## Example Usage    
### Datasource
```hcl
# Datasource to get information of LogicMonitor datasource
data "logicmonitor_Datasource" "my_Datasource" {
       filter = "description~\"datasource test\""
 	   depends_on = [
	   logicmonitor_datasource.my_datasource
 	   ]
}
```

## Argument Reference

The following arguments are supported:
* `filter` - (Optional) Filters the response according to the operator and value specified.More Info: https://www.logicmonitor.com/support/logicmodules/datasources/creating-managing-datasources/creating-datasources. Please refer the filter arguments from resources tab.
* `collector_attribute` - Collector type name only. Use attribute syntax: `collector_attribute = [{ name = "script" }]`.
* `collector_script` - Script fields returned for `script` and `batchscript` collectors: `groovy_script`, `script_type`, `windows_script`, `linux_script`, `windows_cmdline`, `linux_cmdline`, `manual_connections`, and `properties`.
* `collector_attribute_extras` - JSON of the other collector-type fields returned by the API, such as an SNMP `ip` or a JDBC `query` and `password`. Sensitive. Values such as passwords are stored in Terraform state.
* `discovery_method_extras` - JSON of the other active-discovery method fields returned by the API for `auto_discovery_config`. Read-only and sensitive. Recomputed when the discovery method name changes.

* `depends_on` - (Optional) meta-argument within data blocks defers reading of the data source until after all changes to the dependencies have been applied.


## Retrieving multiple matches

`logicmonitor_datasources` returns every datasource that matches `filter` (or all of them, if `filter` is omitted), instead of requiring a filter that narrows the result down to exactly one record.

```hcl
data "logicmonitor_datasources" "all_matches" {
  filter    = "description~\"datasource test\""
  page_size = 300
}

output "datasource_count" {
  value = data.logicmonitor_datasources.all_matches.total
}
```

### Argument Reference

* `filter` - (Optional) Same filter syntax as `logicmonitor_datasource` above. Omit it to retrieve every datasource.
* `page_size` - (Optional) Number of records requested per underlying API page while the data source transparently pages through all matches. Defaults to `300`.
* `fields` - (Optional) Attributes to return for each item, as a list of the snake_case names used in `items`, for example `["id", "name"]`. The API is asked only for these fields, `id` is always returned, and attributes that are not listed hold their zero value (`""`, `0`, or `false`) in `items`. Omit it to return the API's default field set.
* `max_response_mb` - (Optional) Largest response, in MiB, that the data source may build. Terraform limits a single provider response to 256 MB and a plural data source returns all of its items in one response, so the value must be between `1` and `256`. Defaults to `230`. The size is estimated from the first page and from a few pages spread across the result, and a read that is expected to exceed the value fails early with a message instead of failing after every page has been fetched.
* `count_only` - (Optional) When `true`, the data source makes a single API call for one item with only its `id`, returns `total`, and leaves `items` empty. It cannot be combined with `fields`, and the size checks do not apply. Defaults to `false`.

### Attribute Reference

* `total` - Total number of datasource records matching `filter`.
* `items` - List of matching datasource records. Each entry exposes the same read-only attributes as `logicmonitor_datasource` above, so e.g. `data.logicmonitor_datasources.all_matches.items[0].id` is available. Use `fields` to limit the attributes that are returned; see "Recommended fields for import" below for a ready-made list.

### Checking the size first

Terraform limits a single provider response to 256 MB, and a plural data source returns every matching record in one response. To find out how many datasource records a `filter` matches without fetching them, set `count_only`:

```hcl
data "logicmonitor_datasources" "size_check" {
  filter     = "description~\"datasource test\""
  count_only = true
}

output "datasource_matches" {
  value = data.logicmonitor_datasources.size_check.total
}
```

`items` is empty in this mode. Use the total to decide whether to narrow the `filter` or select fewer `fields`.

### When the response is too large

The data source stops as soon as it expects the response to exceed `max_response_mb`, instead of fetching every page and then failing with a gRPC error. For example:

```
matched 40000 Datasource records, projected response ~310 MB exceeds max_response_mb=230 (gRPC limit 256 MB). Narrow "filter", set "fields" to drop large attributes (for example custom_properties), run with count_only = true to check sizes first, or split the read into several data sources.
```

To bring the response under the limit:

* narrow `filter` so fewer records match,
* set `fields` to drop large attributes such as `custom_properties`,
* run with `count_only = true` first to see how many records match, or
* split the read into several data sources with different filters.

### Recommended fields for import

To bring existing records under Terraform management as `logicmonitor_datasource` resources, select every attribute the resource can set. With this `fields` list, each argument can be read from `each.value`, so the imported resources plan with no changes. Arguments that the resource defines as nested blocks are mapped with `dynamic` blocks. `id` is only used as the `for_each` key and the import ID; the resource computes its own `id`. Attributes that are not selected hold their zero value in `items`, so do not map them.

The `import` block is required: without it, Terraform plans to create a new copy of every existing record instead of adopting it. `for_each` in an `import` block needs Terraform 1.7 or later. Before applying, check that the plan reports the records as `to import` and shows `0 to add`.

```hcl
data "logicmonitor_datasources" "import_source" {
  filter = "description~\"datasource test\""
  fields = [
    "access_group_ids",
    "access_groups",
    "applies_to",
    "auto_discovery_config",
    "collect_interval",
    "collect_method",
    "collector_attribute",
    "collector_script",
    "data_points",
    "description",
    "display_name",
    "enable_auto_discovery",
    "enable_eri_discovery",
    "eri_discovery_config",
    "eri_discovery_interval",
    "group",
    "has_multi_instances",
    "id",
    "name",
    "tags",
    "technology",
  ]
}

locals {
  datasources_by_id = {
    for item in data.logicmonitor_datasources.import_source.items :
    tostring(item.id) => item
  }
}

resource "logicmonitor_datasource" "imported" {
  for_each = local.datasources_by_id

  # The list API returns access groups as objects, so the IDs are read from them.
  access_group_ids       = [for group in each.value.access_groups : group.id]
  applies_to             = each.value.applies_to
  collect_interval       = each.value.collect_interval
  collect_method         = each.value.collect_method
  collector_attribute    = each.value.collector_attribute
  data_points            = each.value.data_points
  description            = each.value.description
  display_name           = each.value.display_name
  enable_auto_discovery  = each.value.enable_auto_discovery
  enable_eri_discovery   = each.value.enable_eri_discovery
  eri_discovery_interval = each.value.eri_discovery_interval
  group                  = each.value.group
  has_multi_instances    = each.value.has_multi_instances
  name                   = each.value.name
  tags                   = each.value.tags
  technology             = each.value.technology

  dynamic "auto_discovery_config" {
    for_each = each.value.auto_discovery_config
    content {
      delete_inactive_instance          = auto_discovery_config.value.delete_inactive_instance
      disable_instance                  = auto_discovery_config.value.disable_instance
      filters                           = auto_discovery_config.value.filters
      instance_auto_group_method        = auto_discovery_config.value.instance_auto_group_method
      instance_auto_group_method_params = auto_discovery_config.value.instance_auto_group_method_params
      persistent_instance               = auto_discovery_config.value.persistent_instance
      schedule_interval                 = auto_discovery_config.value.schedule_interval
      show_deleted_instance_days        = auto_discovery_config.value.show_deleted_instance_days

      dynamic "ad_script" {
        for_each = auto_discovery_config.value.ad_script
        content {
          groovy_script = ad_script.value.groovy_script
          linux_cmdline = ad_script.value.linux_cmdline
          linux_script  = ad_script.value.linux_script
          type          = ad_script.value.type
          win_cmdline   = ad_script.value.win_cmdline
          win_script    = ad_script.value.win_script
        }
      }

      dynamic "method" {
        for_each = auto_discovery_config.value.method
        content {
          groovy_script = method.value.groovy_script
          linux_cmdline = method.value.linux_cmdline
          linux_script  = method.value.linux_script
          name          = method.value.name
          type          = method.value.type
          win_cmdline   = method.value.win_cmdline
          win_script    = method.value.win_script
        }
      }
    }
  }

  dynamic "collector_script" {
    for_each = each.value.collector_script
    content {
      groovy_script      = collector_script.value.groovy_script
      linux_cmdline      = collector_script.value.linux_cmdline
      linux_script       = collector_script.value.linux_script
      manual_connections = collector_script.value.manual_connections
      properties         = collector_script.value.properties
      script_type        = collector_script.value.script_type
      windows_cmdline    = collector_script.value.windows_cmdline
      windows_script     = collector_script.value.windows_script
    }
  }

  dynamic "eri_discovery_config" {
    for_each = each.value.eri_discovery_config
    content {
      groovy_script = eri_discovery_config.value.groovy_script
      linux_cmdline = eri_discovery_config.value.linux_cmdline
      linux_script  = eri_discovery_config.value.linux_script
      name          = eri_discovery_config.value.name
      type          = eri_discovery_config.value.type
      win_cmdline   = eri_discovery_config.value.win_cmdline
      win_script    = eri_discovery_config.value.win_script
    }
  }

  lifecycle {
    # Set through access_group_ids. Its other attributes are managed by LogicMonitor.
    ignore_changes = [access_groups]
  }
}

import {
  for_each = local.datasources_by_id

  to = logicmonitor_datasource.imported[each.key]
  id = each.key
}
```