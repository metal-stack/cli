## metalctlv2 ip

manage ip entities

### Synopsis

an ip address of metal-stack.io

### Options

```
  -h, --help[=true|false]   help for ip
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
* [metalctlv2 ip apply](metalctlv2_ip_apply.md)	 - applies one or more ips from a given file
* [metalctlv2 ip create](metalctlv2_ip_create.md)	 - creates the ip
* [metalctlv2 ip delete](metalctlv2_ip_delete.md)	 - deletes the ip
* [metalctlv2 ip describe](metalctlv2_ip_describe.md)	 - describes the ip
* [metalctlv2 ip edit](metalctlv2_ip_edit.md)	 - edit the ip through an editor and update
* [metalctlv2 ip list](metalctlv2_ip_list.md)	 - list all ips
* [metalctlv2 ip update](metalctlv2_ip_update.md)	 - updates the ip

