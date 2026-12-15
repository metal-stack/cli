## metalctlv2 admin

admin commands

### Synopsis

these commands utilize the admin api, which can only be accessed by metal-stack operators.

### Options

```
  -h, --help[=true|false]   help for admin
```

### Options inherited from parent commands

```
      --api-ca string              the path to a PEM file to trust for the api endpoint in addition to the system CAs
      --api-token string           the token used for api requests
      --api-url string             the url to the metal-stack.io api
  -c, --config string              alternative config file path, (default is ~/.metal-stack/config.yaml)
      --debug[=true|false]         debug output
      --force-color[=true|false]   force colored output even without tty
      --no-headers[=true|false]    removes headers from table outputs
  -o, --output-format string       output format (table|wide|markdown|json|yaml|template), wide is a table with more columns. (default "table")
      --template string            output template for template output-format, go template format. For property names inspect the output of -o json or -o yaml for reference.
      --timeout duration           request timeout used for api requests
```

### SEE ALSO

* [metalctlv2](metalctlv2.md)	 - cli for managing entities in metal-stack
* [metalctlv2 admin audit](metalctlv2_admin_audit.md)	 - manage audit entities
* [metalctlv2 admin component](metalctlv2_admin_component.md)	 - manage component entities
* [metalctlv2 admin environment](metalctlv2_admin_environment.md)	 - describes the environment
* [metalctlv2 admin filesystemlayout](metalctlv2_admin_filesystemlayout.md)	 - manage filesystemlayout entities
* [metalctlv2 admin housekeeping](metalctlv2_admin_housekeeping.md)	 - execute housekeeping commands
* [metalctlv2 admin image](metalctlv2_admin_image.md)	 - manage image entities
* [metalctlv2 admin ip](metalctlv2_admin_ip.md)	 - manage ip entities
* [metalctlv2 admin machine](metalctlv2_admin_machine.md)	 - manage machine entities
* [metalctlv2 admin network](metalctlv2_admin_network.md)	 - manage network entities
* [metalctlv2 admin partition](metalctlv2_admin_partition.md)	 - manage partition entities
* [metalctlv2 admin project](metalctlv2_admin_project.md)	 - manage project entities
* [metalctlv2 admin size](metalctlv2_admin_size.md)	 - manage size entities
* [metalctlv2 admin switch](metalctlv2_admin_switch.md)	 - manage switch entities
* [metalctlv2 admin task](metalctlv2_admin_task.md)	 - manage task entities
* [metalctlv2 admin tenant](metalctlv2_admin_tenant.md)	 - manage tenant entities
* [metalctlv2 admin token](metalctlv2_admin_token.md)	 - manage token entities
* [metalctlv2 admin vpn](metalctlv2_admin_vpn.md)	 - manage vpn entities

