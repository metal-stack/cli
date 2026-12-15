## metalctlv2 admin environment update

updates the environment

```
metalctlv2 admin environment update <id> [flags]
```

### Options

```
      --after-login-url string               the url to redirect the browser after successful login
      --bulk-output[=true|false]             when used with --file (bulk operation): prints results at the end as a list. default is printing results intermediately during the operation, which causes single entities to be printed in a row.
      --contact-details string               the contact details for this metal-stack environment
      --description string                   a description of this metal-stack environment
  -f, --file string                          filename of the create or update request in yaml format, or - for stdin.
                                             
                                             Example:
                                             $ metalctlv2 environment describe environment-1 -o yaml > environment.yaml
                                             $ vi environment.yaml
                                             $ # either via stdin
                                             $ cat environment.yaml | metalctlv2 environment update <id> -f -
                                             $ # or via file
                                             $ metalctlv2 environment update <id> -f environment.yaml
                                             
                                             the file can also contain multiple documents and perform a bulk operation.
                                             	
  -h, --help[=true|false]                    help for update
      --name string                          the name of this metal-stack environment
      --skip-security-prompts[=true|false]   skips security prompt for bulk operations
      --timestamps[=true|false]              when used with --file (bulk operation): prints timestamps in-between the operations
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

* [metalctlv2 admin environment](metalctlv2_admin_environment.md)	 - show and update the metal-stack environment

