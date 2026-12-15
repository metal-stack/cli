## metalctlv2 size

manage size entities

### Synopsis

manage sizes which defines the cpu, gpu, memory and storage properties of machines

### Options

```
  -h, --help[=true|false]   help for size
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
* [metalctlv2 size describe](metalctlv2_size_describe.md)	 - describes the size
* [metalctlv2 size imageconstraints](metalctlv2_size_imageconstraints.md)	 - size image-constraints which define which image and size combinations are possible or not
* [metalctlv2 size list](metalctlv2_size_list.md)	 - list all sizes
* [metalctlv2 size reservation](metalctlv2_size_reservation.md)	 - manage reservation entities

