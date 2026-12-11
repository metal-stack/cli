## metalctlv2 project member

manage member entities

### Synopsis

manage api project members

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

* [metalctlv2 project](metalctlv2_project.md)	 - manage project entities
* [metalctlv2 project member apply](metalctlv2_project_member_apply.md)	 - applies one or more members from a given file
* [metalctlv2 project member create](metalctlv2_project_member_create.md)	 - creates the member
* [metalctlv2 project member delete](metalctlv2_project_member_delete.md)	 - deletes the member
* [metalctlv2 project member describe](metalctlv2_project_member_describe.md)	 - describes the member
* [metalctlv2 project member edit](metalctlv2_project_member_edit.md)	 - edit the member through an editor and update
* [metalctlv2 project member leave](metalctlv2_project_member_leave.md)	 - leave the given project
* [metalctlv2 project member list](metalctlv2_project_member_list.md)	 - list all members
* [metalctlv2 project member update](metalctlv2_project_member_update.md)	 - updates the member

