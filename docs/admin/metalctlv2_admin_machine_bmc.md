## metalctlv2 admin machine bmc

get and list machine bmc/ipmi information

### Options

```
  -h, --help[=true|false]   help for bmc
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

* [metalctlv2 admin machine](metalctlv2_admin_machine.md)	 - manage machine entities
* [metalctlv2 admin machine bmc command](metalctlv2_admin_machine_bmc_command.md)	 - send a command to the bmc of a machine
* [metalctlv2 admin machine bmc describe](metalctlv2_admin_machine_bmc_describe.md)	 - get the bmc of a machine
* [metalctlv2 admin machine bmc list](metalctlv2_admin_machine_bmc_list.md)	 - list the bmc of machines

