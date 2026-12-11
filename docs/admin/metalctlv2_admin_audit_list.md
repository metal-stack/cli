## metalctlv2 admin audit list

list all audits

```
metalctlv2 admin audit list [flags]
```

### Options

```
      --body string                  filters audit trace body payloads for the given text (full-text search).
      --from string                  start of range of the audit traces. e.g. 1h, 10m, 2006-01-02 15:04:05
  -h, --help[=true|false]            help for list
      --limit int                    limit the number of audit traces.
      --method string                api method of the audit trace.
      --phase string                 the audit trace phase.
      --prettify-body[=true|false]   attempts to interpret the body as json and prettifies it. (default true)
      --project string               project id of the audit trace
      --request-id string            request id of the audit trace.
      --result-code int32            gRPC result status code of the audit trace.
      --sort-by strings              sort by (comma separated) column(s), sort direction can be changed by appending :asc or :desc behind the column identifier. possible values: id|method|project|timestamp|user
      --source-ip string             source-ip of the audit trace.
      --tenant string                tenant of the audit trace.
      --to string                    end of range of the audit traces. e.g. 1h, 10m, 2006-01-02 15:04:05
      --user string                  user of the audit trace.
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

* [metalctlv2 admin audit](metalctlv2_admin_audit.md)	 - manage audit entities

