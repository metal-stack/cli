## metalctlv2 admin partition update

updates the partition

```
metalctlv2 admin partition update <id> [flags]
```

### Options

```
      --add-labels strings                   labels to add to the partition
      --bulk-output[=true|false]             when used with --file (bulk operation): prints results at the end as a list. default is printing results intermediately during the operation, which causes single entities to be printed in a row.
      --commandline string                   the kernel commandline used by metal-hammer
      --description string                   the description of the partition
      --dns-servers strings                  the dns servers of this partition
  -f, --file string                          filename of the create or update request in yaml format, or - for stdin.
                                             
                                             Example:
                                             $ metalctlv2 partition describe partition-1 -o yaml > partition.yaml
                                             $ vi partition.yaml
                                             $ # either via stdin
                                             $ cat partition.yaml | metalctlv2 partition update <id> -f -
                                             $ # or via file
                                             $ metalctlv2 partition update <id> -f partition.yaml
                                             
                                             the file can also contain multiple documents and perform a bulk operation.
                                             	
  -h, --help[=true|false]                    help for update
      --image-url string                     the url of the boot image used by metal-hammer
      --kernel-url string                    the url of the kernel used by metal-hammer
      --labels strings                       labels to replace for the partition
      --mgmt-service-addresses strings       the management service addresses of this partition, each in the form <ip|host>:<port>
      --ntp-servers strings                  the ntp servers of this partition
      --remove-labels strings                labels to remove to the partition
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

* [metalctlv2 admin partition](metalctlv2_admin_partition.md)	 - manage partition entities

