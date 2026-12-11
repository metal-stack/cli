## metalctlv2 admin task list

list all tasks

```
metalctlv2 admin task list [flags]
```

### Options

```
      --count uint32        the maximum number of tasks to return, if count and since are given whatever condition fires first gets active (default 100)
  -h, --help[=true|false]   help for list
      --queue string        the queue for which tasks should be listed
      --since duration      only return tasks issued within this timespan from now (e.g. 1h), if count and since are given whatever condition fires first gets active
      --sort-by strings     sort by (comma separated) column(s), sort direction can be changed by appending :asc or :desc behind the column identifier. possible values: completed-at|deadline-at|id|last-failed-at|queue|retried|state|type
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

* [metalctlv2 admin task](metalctlv2_admin_task.md)	 - manage task entities

