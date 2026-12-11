## metalctlv2 admin component

manage component entities

### Synopsis

list status of components, e.g. microservices connected to the metal-apiserver

### Options

```
  -h, --help[=true|false]   help for component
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
* [metalctlv2 admin component delete](metalctlv2_admin_component_delete.md)	 - deletes the component
* [metalctlv2 admin component describe](metalctlv2_admin_component_describe.md)	 - describes the component
* [metalctlv2 admin component list](metalctlv2_admin_component_list.md)	 - list all components
* [metalctlv2 admin component prune](metalctlv2_admin_component_prune.md)	 - prune outdated component entries

