## metalctlv2 admin partition

manage partition entities

### Synopsis

manage partitions

### Options

```
  -h, --help[=true|false]   help for partition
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

* [metalctlv2 admin](metalctlv2_admin.md)	 - admin commands
* [metalctlv2 admin partition apply](metalctlv2_admin_partition_apply.md)	 - applies one or more partitions from a given file
* [metalctlv2 admin partition capacity](metalctlv2_admin_partition_capacity.md)	 - show partition capacity
* [metalctlv2 admin partition create](metalctlv2_admin_partition_create.md)	 - creates the partition
* [metalctlv2 admin partition delete](metalctlv2_admin_partition_delete.md)	 - deletes the partition
* [metalctlv2 admin partition describe](metalctlv2_admin_partition_describe.md)	 - describes the partition
* [metalctlv2 admin partition edit](metalctlv2_admin_partition_edit.md)	 - edit the partition through an editor and update
* [metalctlv2 admin partition list](metalctlv2_admin_partition_list.md)	 - list all partitions
* [metalctlv2 admin partition update](metalctlv2_admin_partition_update.md)	 - updates the partition

