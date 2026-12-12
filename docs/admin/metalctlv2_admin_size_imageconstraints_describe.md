## metalctlv2 admin size imageconstraints describe

describes the imageconstraints

```
metalctlv2 admin size imageconstraints describe <id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for describe
      --size string         size id to filter for
```

### Options inherited from parent commands

```
      --api-ca string              the path to a PEM file to trust for the api endpoint in addition to the system CAs
      --api-token string           the token used for api requests
      --api-url string             the url to the metal-stack.io api
  -c, --config string              alternative config file path, (default is ~/.metal-stack/config.yaml)
      --debug[=true|false]         debug output
      --force-color[=true|false]   force colored output even without tty
  -o, --output-format string       output format (table|wide|markdown|json|yaml|template), wide is a table with more columns. (default "table")
      --template string            output template for template output-format, go template format. For property names inspect the output of -o json or -o yaml for reference.
      --timeout duration           request timeout used for api requests
```

### SEE ALSO

* [metalctlv2 admin size imageconstraints](metalctlv2_admin_size_imageconstraints.md)	 - manage imageconstraints entities

