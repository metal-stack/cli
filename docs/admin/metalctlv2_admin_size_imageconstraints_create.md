## metalctlv2 admin size imageconstraints create

creates the imageconstraints

```
metalctlv2 admin size imageconstraints create [flags]
```

### Options

```
      --bulk-output[=true|false]             when used with --file (bulk operation): prints results at the end as a list. default is printing results intermediately during the operation, which causes single entities to be printed in a row.
      --description string                   the description of the size image constraint
  -f, --file string                          filename of the create or update request in yaml format, or - for stdin.
                                             
                                             Example:
                                             $ metalctlv2 imageconstraints describe imageconstraints-1 -o yaml > imageconstraints.yaml
                                             $ vi imageconstraints.yaml
                                             $ # either via stdin
                                             $ cat imageconstraints.yaml | metalctlv2 imageconstraints create -f -
                                             $ # or via file
                                             $ metalctlv2 imageconstraints create -f imageconstraints.yaml
                                             
                                             the file can also contain multiple documents and perform a bulk operation.
                                             	
  -h, --help[=true|false]                    help for create
      --image-constraint stringArray         image constraint in the form <image>=<semver-match>, e.g. ubuntu=">= 24.04", can be given multiple times
      --labels strings                       labels to add to the size image constraint
      --name string                          the name of the size image constraint
      --size string                          the size id the image constraints apply to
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
  -o, --output-format string       output format (table|wide|markdown|json|yaml|template), wide is a table with more columns. (default "table")
      --template string            output template for template output-format, go template format. For property names inspect the output of -o json or -o yaml for reference.
      --timeout duration           request timeout used for api requests
```

### SEE ALSO

* [metalctlv2 admin size imageconstraints](metalctlv2_admin_size_imageconstraints.md)	 - manage imageconstraints entities

