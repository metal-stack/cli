## metalctlv2 admin machine create

creates the machine

```
metalctlv2 admin machine create [flags]
```

### Examples

```
machine create can be done in two different ways:

- default with automatic allocation:

	metalctl machine create \
		--hostname worker01 \
		--name worker \
		--image ubuntu-18.04 \ # query available with: metalctl image list
		--size t1-small-x86 \  # query available with: metalctl size list
		--partition test \     # query available with: metalctl partition list
		--project cluster01 \
		--sshpublickey "@~/.ssh/id_rsa.pub"

- for metal administration with reserved machines:

	reserve a machine you want to allocate:

	metalctl machine reserve 00000000-0000-0000-0000-0cc47ae54694 --description "blocked for maintenance"

	allocate this machine:

	metalctl machine create \
		--hostname worker01 \
		--name worker \
		--image ubuntu-18.04 \ # query available with: metalctl image list
		--project cluster01 \
		--sshpublickey "@~/.ssh/id_rsa.pub" \
		--id 00000000-0000-0000-0000-0cc47ae54694

after you do not want to use this machine exclusive, remove the reservation:

metalctl machine reserve 00000000-0000-0000-0000-0cc47ae54694 --remove

Once created the machine installation can not be modified anymore.

```

### Options

```
      --allocation-type string               allocation type, can be either machine|firewall (default "machine")
      --bulk-output[=true|false]             when used with --file (bulk operation): prints results at the end as a list. default is printing results intermediately during the operation, which causes single entities to be printed in a row.
      --description string                   Description of the machine to create. [optional]
      --dns-servers strings                  dns servers to add to the machine or firewall. [optional]
  -f, --file string                          filename of the create or update request in yaml format, or - for stdin.
                                             
                                             Example:
                                             $ metalctlv2 machine describe machine-1 -o yaml > machine.yaml
                                             $ vi machine.yaml
                                             $ # either via stdin
                                             $ cat machine.yaml | metalctlv2 machine create -f -
                                             $ # or via file
                                             $ metalctlv2 machine create -f machine.yaml
                                             
                                             the file can also contain multiple documents and perform a bulk operation.
                                             	
      --filesystem-layout string             Filesystemlayout to use during machine installation. [optional]
  -h, --help[=true|false]                    help for create
      --hostname string                      Hostname of the machine. [required]
      --id string                            id of the machine to create. [optional]
      --image string                         OS Image to install. [required]
      --labels strings                       labels to add to the machine, use it like: --labels "a=b" or --labels "a=".
      --name string                          Name of the machine. [optional]
      --networks strings                     Adds a network. Usage: [--networks NETWORK[:ip[;ip]][,NETWORK[:ip[;ip]]...
                                             NETWORK specifies the name or id of an existing network.
                                             IPs can be added per network colon separated, these ips must be already allocated upfront. If no ip(s) are specified per network, one ip per network is allocated.
                                             
      --ntp-servers strings                  ntp servers to add to the machine or firewall. [optional]
      --partition string                     partition/datacenter where the machine is created. [required, except for reserved machines]
      --placement-labels strings             placement tags used for rack spreading
  -p, --project string                       Project where the machine should belong to. [required]
      --size string                          Size of the machine. [required, except for reserved machines]
      --skip-security-prompts[=true|false]   skips security prompt for bulk operations
  -i, --ssh-public-key stringArray           SSH public key for access via ssh and console. [optional]
                                             Multiple keys can be passed by doing -i [key] -i [key] ...
                                             Can be either the public keys as strings, or pointing to the public keys file to use e.g.: "@~/.ssh/id_rsa.pub".
                                             If ~/.ssh/[id_ed25519.pub | id_rsa.pub | id_dsa.pub] is present it will be picked as default, matching the first one in this order.
      --timestamps[=true|false]              when used with --file (bulk operation): prints timestamps in-between the operations
      --userdata string                      cloud-init.io compatible userdata. [optional]
                                             Can be either the userdata as string, or pointing to the userdata file to use e.g.: "@/tmp/userdata.cfg".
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

* [metalctlv2 admin machine](metalctlv2_admin_machine.md)	 - manage machine entities

