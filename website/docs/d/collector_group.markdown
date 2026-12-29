---
layout: "logicmonitor"
page_title: "LogicMonitor: logicmonitor_collector_group"
sidebar_current: "docs-logicmonitor-datasources-collector-group"
description: |-
  Get information on a LogicMonitor collector group resource
---

# logicmonitor_collector_group

This can be used to get information on a LogicMonitor collector group resource given a filter value from argument list

## Example Usage    
### CollectorGroup
```hcl
# Datasource to get information of LogicMonitor collector group
data "logicmonitor_CollectorGroup" "my_CollectorGroup" {
        filter = "description~\"Group for collectors dedicated to testing purpose\""
        depends_on = [
            logicmonitor_collector_group.my_collector_group
        ]
}
```

## Argument Reference

The following arguments are supported:
* `filter` - (Optional) Filters the response according to the operator and value specified.More Info: https://www.logicmonitor.com/support/adding-collector-groups. Please refer the filter arguments from resources tab.

* `depends_on` - (Optional) meta-argument within data blocks defers reading of the data source until after all changes to the dependencies have been applied.


## Retrieving multiple matches

`logicmonitor_collector_groups` returns every collector group that matches `filter` (or all of them, if `filter` is omitted), instead of requiring a filter that narrows the result down to exactly one record.

```hcl
data "logicmonitor_collector_groups" "all_matches" {
  filter    = "description~\"Group for collectors dedicated to testing purpose\""
  page_size = 300
}

output "collector_group_count" {
  value = data.logicmonitor_collector_groups.all_matches.total
}
```

### Argument Reference

* `filter` - (Optional) Same filter syntax as `logicmonitor_collector_group` above. Omit it to retrieve every collector group.
* `page_size` - (Optional) Number of records requested per underlying API page while the data source transparently pages through all matches. Defaults to `300`.
* `fields` - (Optional) Attributes to return for each item, as a list of the snake_case names used in `items`, for example `["id", "name"]`. The API is asked only for these fields, `id` is always returned, and attributes that are not listed hold their zero value (`""`, `0`, or `false`) in `items`. Omit it to return the API's default field set.
* `max_response_mb` - (Optional) Largest response, in MiB, that the data source may build. Terraform limits a single provider response to 256 MB and a plural data source returns all of its items in one response, so the value must be between `1` and `256`. Defaults to `230`. The size is estimated from the first page and from a few pages spread across the result, and a read that is expected to exceed the value fails early with a message instead of failing after every page has been fetched.
* `count_only` - (Optional) When `true`, the data source makes a single API call for one item with only its `id`, returns `total`, and leaves `items` empty. It cannot be combined with `fields`, and the size checks do not apply. Defaults to `false`.

### Attribute Reference

* `total` - Total number of collector group records matching `filter`.
* `items` - List of matching collector group records. Each entry exposes the same read-only attributes as `logicmonitor_collector_group` above, so e.g. `data.logicmonitor_collector_groups.all_matches.items[0].id` is available. Use `fields` to limit the attributes that are returned; see "Recommended fields for import" below for a ready-made list.

### Checking the size first

Terraform limits a single provider response to 256 MB, and a plural data source returns every matching record in one response. To find out how many collector group records a `filter` matches without fetching them, set `count_only`:

```hcl
data "logicmonitor_collector_groups" "size_check" {
  filter     = "description~\"Group for collectors dedicated to testing purpose\""
  count_only = true
}

output "collector_group_matches" {
  value = data.logicmonitor_collector_groups.size_check.total
}
```

`items` is empty in this mode. Use the total to decide whether to narrow the `filter` or select fewer `fields`.

### When the response is too large

The data source stops as soon as it expects the response to exceed `max_response_mb`, instead of fetching every page and then failing with a gRPC error. For example:

```
matched 40000 CollectorGroup records, projected response ~310 MB exceeds max_response_mb=230 (gRPC limit 256 MB). Narrow "filter", set "fields" to drop large attributes (for example custom_properties), run with count_only = true to check sizes first, or split the read into several data sources.
```

To bring the response under the limit:

* narrow `filter` so fewer records match,
* set `fields` to drop large attributes such as `custom_properties`,
* run with `count_only = true` first to see how many records match, or
* split the read into several data sources with different filters.

### Recommended fields for import

To bring existing records under Terraform management as `logicmonitor_collector_group` resources, select every attribute the resource can set. With this `fields` list, each argument can be read from `each.value`, so the imported resources plan with no changes. Arguments that the resource defines as nested blocks are mapped with `dynamic` blocks. `id` is only used as the `for_each` key and the import ID; the resource computes its own `id`. Attributes that are not selected hold their zero value in `items`, so do not map them.

The `import` block is required: without it, Terraform plans to create a new copy of every existing record instead of adopting it. `for_each` in an `import` block needs Terraform 1.7 or later. Before applying, check that the plan reports the records as `to import` and shows `0 to add`.

```hcl
data "logicmonitor_collector_groups" "import_source" {
  filter = "description~\"Group for collectors dedicated to testing purpose\""
  fields = [
    "auto_balance",
    "auto_balance_instance_count_threshold",
    "auto_balance_strategy",
    "custom_properties",
    "description",
    "id",
    "name",
  ]
}

locals {
  collector_groups_by_id = {
    for item in data.logicmonitor_collector_groups.import_source.items :
    tostring(item.id) => item
  }
}

resource "logicmonitor_collector_group" "imported" {
  for_each = local.collector_groups_by_id

  auto_balance                          = each.value.auto_balance
  auto_balance_instance_count_threshold = each.value.auto_balance_instance_count_threshold
  auto_balance_strategy                 = each.value.auto_balance_strategy
  custom_properties                     = each.value.custom_properties
  description                           = each.value.description
  name                                  = each.value.name
}

import {
  for_each = local.collector_groups_by_id

  to = logicmonitor_collector_group.imported[each.key]
  id = each.key
}
```