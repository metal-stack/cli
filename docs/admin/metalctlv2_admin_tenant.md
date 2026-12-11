## metalctlv2 admin tenant

manage tenant entities

### Synopsis

manage api tenants

### Options

```
  -h, --help[=true|false]   help for tenant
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
* [metalctlv2 admin tenant apply](metalctlv2_admin_tenant_apply.md)	 - applies one or more tenants from a given file
* [metalctlv2 admin tenant create](metalctlv2_admin_tenant_create.md)	 - creates the tenant
* [metalctlv2 admin tenant delete](metalctlv2_admin_tenant_delete.md)	 - deletes the tenant
* [metalctlv2 admin tenant describe](metalctlv2_admin_tenant_describe.md)	 - describes the tenant
* [metalctlv2 admin tenant edit](metalctlv2_admin_tenant_edit.md)	 - edit the tenant through an editor and update
* [metalctlv2 admin tenant list](metalctlv2_admin_tenant_list.md)	 - list all tenants
* [metalctlv2 admin tenant update](metalctlv2_admin_tenant_update.md)	 - updates the tenant

