---
layout: "logicmonitor"
page_title: "LogicMonitor: logicmonitor_propertysource"
sidebar_current: "docs-logicmonitor-resource-propertysource"
description: |-
  Provides a LogicMonitor PropertySource resource. This can be used to create and manage LogicMonitor PropertySources.
---

# logicmonitor_propertysource

Provides a LogicMonitor PropertySource resource. This can be used to create and manage LogicMonitor PropertySources.

Updates are PATCH requests with only the changed arguments, so fields this resource does not manage are kept.

## Example Usage
```hcl
resource "logicmonitor_propertysource" "puppet" {
  name          = "addCategory_Puppet"
  description   = "Adds the Puppet category to hosts that run the Puppet agent"
  group         = "Linux"
  tags          = "linux,puppet"
  applies_to    = "isLinux()"
  groovy_script = file("${path.module}/PropertySource_Puppet.groovy")
}
```

## Argument Reference

The following arguments are **required**:
* `name` - The name of the PropertySource. Must be unique. (string)

The following arguments are **optional**:
* `description` - The description. (string)
* `group` - The group the PropertySource is in. (string)
* `tags` - Comma-separated tags. LogicMonitor sorts them; a different order is not a change. (string)
* `technology` - The technical notes. (string)
* `applies_to` - The AppliesTo expression. (string)
* `script_type` - `embed` (Groovy, the default) or `powerShell`. (string)
* `groovy_script` - The Groovy script, for `script_type = "embed"`. (string)
* `windows_script` - The PowerShell script, for `script_type = "powerShell"`. (string)
* `linux_script` - The Linux script. (string)
* `windows_cmdline` - The Windows command line. (string)
* `linux_cmdline` - The Linux command line. (string)
* `interval` - The run interval in seconds; 0 runs it only when Active Discovery runs. (int)
* `data_type` - `0` for properties, `1` for ERI (topology) output. (int)
* `access_group_ids` - The access group ids. (list of int)

## Import

PropertySources can be imported using their id:

```
$ terraform import logicmonitor_propertysource.puppet 231
```

or generated with an `import` block and `terraform plan -generate-config-out=generated.tf`.
