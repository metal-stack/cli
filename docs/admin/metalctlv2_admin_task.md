## metalctlv2 admin task

manage task entities

### Synopsis

get task insights

### Options

```
  -h, --help[=true|false]   help for task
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
* [metalctlv2 admin task delete](metalctlv2_admin_task_delete.md)	 - deletes the task
* [metalctlv2 admin task describe](metalctlv2_admin_task_describe.md)	 - describes the task
* [metalctlv2 admin task list](metalctlv2_admin_task_list.md)	 - list all tasks
* [metalctlv2 admin task queues](metalctlv2_admin_task_queues.md)	 - list all queues

