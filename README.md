# Deploying to an iximiuz Ubuntu VM

This challenge deploys the Go application to a **separate Ubuntu playground VM**
using Ansible and systemd. It replaces the AWS EC2 portion of the lab: iximiuz
provides the VM, so no AWS account, payment card, AWS CLI, or Terraform setup is
needed. The VM is still a computer hosted elsewhere; iximiuz handles creating
and exposing it.

## What maps from AWS to iximiuz?

| AWS lab concept | This challenge |
| --- | --- |
| EC2 instance / AMI | A new Ubuntu VM started in iximiuz |
| AWS region | The playground location selected by iximiuz |
| Security group allowing SSH | iximiuz's SSH access and the VM's SSH key |
| Public IP / network routing | The SSH endpoint shown by iximiuz |
| Terraform apply / destroy | Start and stop or delete the playground VM in iximiuz |
| EC2 application port | Expose port `4444` in iximiuz |
| Cloud-init / instance configuration | Ansible playbook `playbook.yml` |

Unlike AWS, this setup does not provision infrastructure through Terraform.
Create the second VM in the iximiuz interface, then Ansible configures and
deploys the application onto it.

## Prerequisites

- An iximiuz Ubuntu playground VM separate from the machine where you run
  Ansible.
- SSH access details from iximiuz: host, SSH port, username, and private key.
  Keep the private key secret; do not commit it to this repository.
- Ansible on the machine where you run the deployment commands.
- Go installed on that machine to build the application.

On the Ubuntu VM, make sure Python 3 is available (Ansible uses it on the
managed host). The SSH user must be able to run `sudo`; if sudo prompts for a
password, add `-K` to the playbook command below.

## Build and deploy

Run these commands from the repository root on the Ansible control machine.
Set the connection values to the ones shown for your iximiuz VM:

```sh
export IXIMIUZ_HOST='<VM SSH host or address>'
export IXIMIUZ_SSH_PORT='<SSH port shown by iximiuz, usually 22>'
export IXIMIUZ_USER='<SSH username>'
export IXIMIUZ_SSH_KEY="$HOME/.ssh/<private-key-file>"

# If iximiuz uses the standard SSH port, this can be set to 22.
: "${IXIMIUZ_SSH_PORT:=22}"

go test ./...
CGO_ENABLED=0 GOOS=linux go build -o main .
ansible -i hosts.ini targets -m ping \
  -e "ansible_host=$IXIMIUZ_HOST ansible_port=$IXIMIUZ_SSH_PORT" \
  -u "$IXIMIUZ_USER" --private-key "$IXIMIUZ_SSH_KEY"
ansible-playbook -i hosts.ini playbook.yml \
  -e "ansible_host=$IXIMIUZ_HOST ansible_port=$IXIMIUZ_SSH_PORT" \
  -u "$IXIMIUZ_USER" --private-key "$IXIMIUZ_SSH_KEY"
```

The playbook creates a restricted `myapp` system user, installs the binary and
systemd unit, and enables the service at boot. It expects the built binary at
`./main` on the control machine. If sudo requires a password, append `-K` to
the `ansible-playbook` command.

In the iximiuz playground interface, expose/forward **TCP port 4444** for the
Ubuntu VM. Open the resulting iximiuz URL in a browser, or test it with
`curl '<iximiuz-forwarded-URL>'`. The application returns JSON containing the
request host.

To check the service on the VM:

```sh
sudo systemctl status myapp.service
```

## Cleanup

When finished, stop or delete the Ubuntu VM from the iximiuz interface and
disable its exposed port. This workflow creates no AWS resources; follow
iximiuz's own usage limits and expiry rules. If you reuse the VM and want to
remove the app first, run:

```sh
sudo systemctl disable --now myapp.service
sudo rm -f /etc/systemd/system/myapp.service /opt/myapp/myapp
sudo systemctl daemon-reload
```
