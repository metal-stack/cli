## metalctlv2 admin project

manage project entities

### Synopsis

manage api projects

### Options

```
  -h, --help[=true|false]   help for project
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
* [metalctlv2 admin project apply](metalctlv2_admin_project_apply.md)	 - applies one or more projects from a given file
* [metalctlv2 admin project create](metalctlv2_admin_project_create.md)	 - creates the project
* [metalctlv2 admin project delete](metalctlv2_admin_project_delete.md)	 - deletes the project
* [metalctlv2 admin project describe](metalctlv2_admin_project_describe.md)	 - describes the project
* [metalctlv2 admin project edit](metalctlv2_admin_project_edit.md)	 - edit the project through an editor and update
* [metalctlv2 admin project list](metalctlv2_admin_project_list.md)	 - list all projects
* [metalctlv2 admin project update](metalctlv2_admin_project_update.md)	 - updates the project

