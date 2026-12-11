## metalctlv2 context update

update a cli context

```
metalctlv2 context update <context-name> [flags]
```

### Options

```
      --activate[=true|false]    immediately switches to the new context
      --api-ca string            sets the path to a PEM file with a CA in addition to the system CAs for this context
      --api-token string         sets the api-token for this context
      --api-url string           sets the api-url for this context
      --default-project string   sets a default project to act on
  -h, --help[=true|false]        help for update
      --provider string          sets the login provider for this context
      --timeout duration         sets a default request timeout
```

### Options inherited from parent commands

```
  -c, --config string              alternative config file path, (default is ~/.metal-stack/config.yaml)
      --debug[=true|false]         debug output
      --force-color[=true|false]   force colored output even without tty
      --no-headers[=true|false]    removes headers from table outputs
  -o, --output-format string       output format (table|wide|markdown|json|yaml|template), wide is a table with more columns. (default "table")
      --template string            output template for template output-format, go template format. For property names inspect the output of -o json or -o yaml for reference.
```

### SEE ALSO

* [metalctlv2 context](metalctlv2_context.md)	 - manage cli contexts

