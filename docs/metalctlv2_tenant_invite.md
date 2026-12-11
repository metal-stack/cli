## metalctlv2 tenant invite

manage tenant invites

### Options

```
  -h, --help[=true|false]   help for invite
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
* [metalctlv2 tenant invite delete](metalctlv2_tenant_invite_delete.md)	 - deletes a pending invite
* [metalctlv2 tenant invite generate-join-secret](metalctlv2_tenant_invite_generate-join-secret.md)	 - generate an invite secret to share with the new member
* [metalctlv2 tenant invite join](metalctlv2_tenant_invite_join.md)	 - join a tenant of someone who shared an invite secret with you
* [metalctlv2 tenant invite list](metalctlv2_tenant_invite_list.md)	 - lists the currently pending invites

