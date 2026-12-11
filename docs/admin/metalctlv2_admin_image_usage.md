## metalctlv2 admin image usage

show image usage

```
metalctlv2 admin image usage [flags]
```

### Options

```
      --classification string   image classification to filter for
      --description string      image description to filter for
      --feature string          image feature to filter for, can be either machine|firewall
  -h, --help[=true|false]       help for usage
      --id string               image id to filter for
      --name string             image name to filter for
      --os string               image os to filter for
      --version string          image version to filter for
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

* [metalctlv2 admin image](metalctlv2_admin_image.md)	 - manage image entities

