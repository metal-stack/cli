## metalctlv2 admin environment

show and update the metal-stack environment

### Synopsis

manage metal-stack environment details

```
metalctlv2 admin environment [flags]
```

### Options

```
  -h, --help[=true|false]   help for environment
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

* [metalctlv2 admin](metalctlv2_admin.md)	 - admin commands
* [metalctlv2 admin environment apply](metalctlv2_admin_environment_apply.md)	 - applies one or more environment from a given file
* [metalctlv2 admin environment describe](metalctlv2_admin_environment_describe.md)	 - describes the environment
* [metalctlv2 admin environment update](metalctlv2_admin_environment_update.md)	 - updates the environment

