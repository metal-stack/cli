## metalctlv2 admin switch port

sets the given switch port state up or down

### Options

```
  -h, --help[=true|false]   help for port
      --port string         the port to be changed.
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

* [metalctlv2 admin switch](metalctlv2_admin_switch.md)	 - manage switch entities
* [metalctlv2 admin switch port down](metalctlv2_admin_switch_port_down.md)	 - sets the given switch port state down
* [metalctlv2 admin switch port up](metalctlv2_admin_switch_port_up.md)	 - sets the given switch port state up

