## metalctlv2 machine

manage machine entities

### Synopsis

allocate a machine

### Options

```
  -h, --help[=true|false]   help for machine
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

* [metalctlv2](metalctlv2.md)	 - cli for managing entities in metal-stack
* [metalctlv2 machine apply](metalctlv2_machine_apply.md)	 - applies one or more machines from a given file
* [metalctlv2 machine console](metalctlv2_machine_console.md)	 - establishes a connection to the serial console of a machine. for authentication at the metal-console it uses the token and the machine ssh key that was used when creating the machine.
* [metalctlv2 machine create](metalctlv2_machine_create.md)	 - creates the machine
* [metalctlv2 machine delete](metalctlv2_machine_delete.md)	 - deletes the machine
* [metalctlv2 machine describe](metalctlv2_machine_describe.md)	 - describes the machine
* [metalctlv2 machine edit](metalctlv2_machine_edit.md)	 - edit the machine through an editor and update
* [metalctlv2 machine list](metalctlv2_machine_list.md)	 - list all machines
* [metalctlv2 machine update](metalctlv2_machine_update.md)	 - updates the machine

