---
layout: "logicmonitor"
page_title: "LogicMonitor: logicmonitor_eventsource"
sidebar_current: "docs-logicmonitor-resource-eventsource"
description: |-
  Provides a LogicMonitor EventSource resource. This can be used to create and manage LogicMonitor EventSources.
---

# logicmonitor_eventsource

Provides a LogicMonitor EventSource resource. This can be used to create and manage LogicMonitor EventSources.

Updates are PATCH requests with only the changed arguments, so fields this resource does not manage (the
collector-specific ones such as `dimension` or `query`) are kept.

## Example Usage
```hcl
resource "logicmonitor_eventsource" "flashblade_alerts" {
  name                 = "PureStorage_FB_Alerts"
  collector            = "scriptevent"
  applies_to           = "hasCategory(\"PureStorageFB\")"
  script_type          = "embed"
  groovy_script        = file("${path.module}/EventSource_PureStorage_FB_Alerts.groovy")
  schedule             = 300
  alert_level          = "warn"
  alert_effective_ival = 60

  filters {
    name     = "message"
    operator = "Contain"
    value    = "test"
  }
}
```

## Argument Reference

The following arguments are **required**:
* `name` - The name of the EventSource. Must be unique. (string)
* `collector` - The collector type, e.g. `scriptevent`, `wineventlog`, `awshealth`. (string)

The following arguments are **optional**:
* `description`, `group`, `tags`, `technology` - Description, group, comma-separated tags and technical notes. (string)
* `applies_to` - The AppliesTo expression. (string)
* `script_type` - `embed` (Groovy) or `powerShell`, for script collectors. (string)
* `groovy_script`, `windows_script`, `linux_script`, `windows_cmdline`, `linux_cmdline` - The script and command lines. (string)
* `schedule` - How often the script runs, in seconds. (int)
* `alert_level` - `warn`, `error`, `critical`, or `doMapping`. (string)
* `alert_effective_ival` - Minutes an event alert stays active, 5-5760. Defaults to 60. (int)
* `alert_subject_template`, `alert_body_template` - Alert message templates. (string)
* `suppress_duplicates_es` - Suppress duplicate events. (bool)
* `clear_after_ack` - Clear the alert once it is acknowledged. (bool)
* `filters` - Event filters, in order: `name`, `operator` (required), `value`, `comment`. LogicMonitor gives filters new
  ids on every update, so they are compared by content. (list)
* `access_group_ids` - The access group ids. (list of int)

## Import

EventSources can be imported using their id:

```
$ terraform import logicmonitor_eventsource.flashblade_alerts 37
```

or generated with an `import` block and `terraform plan -generate-config-out=generated.tf`.
