## metalctlv2 admin network list

list all networks

```
metalctlv2 admin network list [flags]
```

### Options

```
      --addressfamily string           addressfamily to filter, either ipv4 or ipv6 [optional]
      --description string             description to filter [optional]
      --destination-prefixes strings   destination prefixes to filter
  -h, --help[=true|false]              help for list
      --id string                      ID to filter [optional]
      --labels strings                 labels to filter [optional]
      --name string                    name to filter [optional]
      --nat-type string                nat type of the network. [optional]
      --parent-network string          parent network to filter [optional]
      --partition string               partition to filter [optional]
      --prefixes strings               prefixes to filter
      --project string                 project to filter [optional]
      --sort-by strings                sort by (comma separated) column(s), sort direction can be changed by appending :asc or :desc behind the column identifier. possible values: description|id|name|partition|project
  -t, --type string                    type of the network. [optional]
      --vrf uint32                     vrf to filter [optional]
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

* [metalctlv2 admin network](metalctlv2_admin_network.md)	 - manage network entities

