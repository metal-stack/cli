## metalctlv2

cli for managing entities in metal-stack

### Synopsis

Global flags can also be set with environment variables.
The variable name is the flag name in uppercase with the prefix METALCTLV2_ and '-' replaced by '_', e.g. --api-url becomes METALCTLV2_API_URL.
The prefix METAL_STACK_ is still supported but deprecated.

### Options

```
      --api-ca string              the path to a PEM file to trust for the api endpoint in addition to the system CAs
      --api-token string           the token used for api requests
      --api-url string             the url to the metal-stack.io api
  -c, --config string              alternative config file path, (default is ~/.metal-stack/config.yaml)
      --debug[=true|false]         debug output
      --force-color[=true|false]   force colored output even without tty
  -h, --help[=true|false]          help for metalctlv2
      --no-headers[=true|false]    removes headers from table outputs
  -o, --output-format string       output format (table|wide|markdown|json|yaml|template), wide is a table with more columns. (default "table")
      --template string            output template for template output-format, go template format. For property names inspect the output of -o json or -o yaml for reference.
      --timeout duration           request timeout used for api requests
```

### SEE ALSO

* [metalctlv2 api-methods](metalctlv2_api-methods.md)	 - show available api-methods of the metal-stack.io api
* [metalctlv2 audit](metalctlv2_audit.md)	 - manage audit entities
* [metalctlv2 completion](metalctlv2_completion.md)	 - Generate the autocompletion script for the specified shell
* [metalctlv2 context](metalctlv2_context.md)	 - manage cli contexts
* [metalctlv2 filesystemlayout](metalctlv2_filesystemlayout.md)	 - manage filesystemlayout entities
* [metalctlv2 health](metalctlv2_health.md)	 - print the client and server health information
* [metalctlv2 image](metalctlv2_image.md)	 - manage image entities
* [metalctlv2 ip](metalctlv2_ip.md)	 - manage ip entities
* [metalctlv2 login](metalctlv2_login.md)	 - login
* [metalctlv2 logout](metalctlv2_logout.md)	 - logout
* [metalctlv2 machine](metalctlv2_machine.md)	 - manage machine entities
* [metalctlv2 markdown](metalctlv2_markdown.md)	 - create markdown documentation
* [metalctlv2 network](metalctlv2_network.md)	 - manage network entities
* [metalctlv2 partition](metalctlv2_partition.md)	 - manage partition entities
* [metalctlv2 project](metalctlv2_project.md)	 - manage project entities
* [metalctlv2 size](metalctlv2_size.md)	 - manage size entities
* [metalctlv2 tenant](metalctlv2_tenant.md)	 - manage tenant entities
* [metalctlv2 token](metalctlv2_token.md)	 - manage token entities
* [metalctlv2 user](metalctlv2_user.md)	 - manage user entities
* [metalctlv2 version](metalctlv2_version.md)	 - print the client and server version information

