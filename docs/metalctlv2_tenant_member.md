## metalctlv2 tenant member

manage member entities

### Synopsis

manage api tenant members

### Options

```
  -h, --help[=true|false]   help for member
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

* [metalctlv2 tenant](metalctlv2_tenant.md)	 - manage tenant entities
* [metalctlv2 tenant member apply](metalctlv2_tenant_member_apply.md)	 - applies one or more members from a given file
* [metalctlv2 tenant member create](metalctlv2_tenant_member_create.md)	 - creates the member
* [metalctlv2 tenant member delete](metalctlv2_tenant_member_delete.md)	 - deletes the member
* [metalctlv2 tenant member describe](metalctlv2_tenant_member_describe.md)	 - describes the member
* [metalctlv2 tenant member edit](metalctlv2_tenant_member_edit.md)	 - edit the member through an editor and update
* [metalctlv2 tenant member leave](metalctlv2_tenant_member_leave.md)	 - leave the given tenant
* [metalctlv2 tenant member list](metalctlv2_tenant_member_list.md)	 - list all members
* [metalctlv2 tenant member update](metalctlv2_tenant_member_update.md)	 - updates the member

