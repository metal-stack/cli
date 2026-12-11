## metalctlv2 admin image

manage image entities

### Synopsis

manage images which are used to be installed on machines and firewalls

### Options

```
  -h, --help[=true|false]   help for image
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
* [metalctlv2 admin image apply](metalctlv2_admin_image_apply.md)	 - applies one or more images from a given file
* [metalctlv2 admin image create](metalctlv2_admin_image_create.md)	 - creates the image
* [metalctlv2 admin image delete](metalctlv2_admin_image_delete.md)	 - deletes the image
* [metalctlv2 admin image describe](metalctlv2_admin_image_describe.md)	 - describes the image
* [metalctlv2 admin image edit](metalctlv2_admin_image_edit.md)	 - edit the image through an editor and update
* [metalctlv2 admin image list](metalctlv2_admin_image_list.md)	 - list all images
* [metalctlv2 admin image update](metalctlv2_admin_image_update.md)	 - updates the image
* [metalctlv2 admin image usage](metalctlv2_admin_image_usage.md)	 - show image usage

