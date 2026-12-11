## metalctlv2 admin tenant create

creates the tenant

```
metalctlv2 admin tenant create [flags]
```

### Options

```
      --avatar-url string                    the avatar url of the tenant to create
      --bulk-output[=true|false]             when used with --file (bulk operation): prints results at the end as a list. default is printing results intermediately during the operation, which causes single entities to be printed in a row.
      --description string                   the description of the tenant to create
      --email string                         the email of the tenant to create
  -f, --file string                          filename of the create or update request in yaml format, or - for stdin.
                                             
                                             Example:
                                             $ metalctlv2 tenant describe tenant-1 -o yaml > tenant.yaml
                                             $ vi tenant.yaml
                                             $ # either via stdin
                                             $ cat tenant.yaml | metalctlv2 tenant create -f -
                                             $ # or via file
                                             $ metalctlv2 tenant create -f tenant.yaml
                                             
                                             the file can also contain multiple documents and perform a bulk operation.
                                             	
  -h, --help[=true|false]                    help for create
      --login string                         the login id of the tenant to create
      --name string                          the name of the tenant to create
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
      --no-headers[=true|false]    removes headers from table outputs
  -o, --output-format string       output format (table|wide|markdown|json|yaml|template), wide is a table with more columns. (default "table")
      --template string            output template for template output-format, go template format. For property names inspect the output of -o json or -o yaml for reference.
      --timeout duration           request timeout used for api requests
```

### SEE ALSO

* [metalctlv2 admin tenant](metalctlv2_admin_tenant.md)	 - manage tenant entities

