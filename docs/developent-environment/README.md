# Development environment

This document describes how to replicate a development environment.

# Overview

My development environment consists of several parts:

- VMs for registry and runners
- Local docker for image generation and registry push
- SurrealDB for persistency
- Grafana stack to collect telemetry

# Setting up from Docker compose templates

In the folder `infrastructure` you can find the same template that I am using for my development environment. They are not meant to be "production ready" but to be convenient for development.
You  can deploy those Docker compose template right away on your local machine. Please, follows `README.md` that you can find inside each subfolder to find details on the development process.

# Setting up VMs

I use VMs to run multiple instances of runner and simulate a multi node runner setup. My go to OS is [Alpine linux](https://www.alpinelinux.org/) a lightweight distro chosen to save resources. You are free to choose a different distro if you know how to configure it properly.
I use KVM with QEMU and Virtual Machine Manager to manage all my VMs.

My VM configuration looks like this:
- 1 CPU core
- 1GiB RAM
- 4GiB storage
- Default NAT device for networking

## Preparing a VM

Install Alpine Linux following [this guide](https://wiki.alpinelinux.org/wiki/Installation), no special setup required.

### Install dependencies

```bash
apk add openssh docker docker-cli-compose
rc-update add docker default
service docker start
addgroup ${USER} docker
rc-update add sshd default
```

### Configure access to Docker Registry
Configure the file `/etc/docker/daemon.json` as described in the file [`registry/README.md`](../../infrastructure/registry/README.md).

### Configure SSH

Edit the file `/etc/ssh/sshd_config` by removing the `#` at the following line:

```
#PermitRootLogin yes
```

### Install the Runner

Install Go v1.25.5 (find a guide online, depending on when you are doing this process, you may need to enable other software repositories).

Copy the source code of the runner inside the VM (I use SCP for simplicity).

Compile the code with `go build`.

Copy the binary into `/usr/bin/airone-runner`.

Configure the init script to run automatically the script at boot `/etc/init.d/airone-runner`:

```
#!/sbin/openrc-run

pre_start() {
    mkdir /var/run/airone | true
}

start() {
    ebegin "starting airone runner"
    start-stop-daemon --start \
        --exec /usr/bin/airone-runner \
        --pidfile /var/run/airone/runner.pid
        --background \
        -- \
        --otel-endpoint {OTEL_HOST_AND_PORT} \
        --instance-id {NAME_OF_THE_RUNNER} \
        --host {IP_OF_DOCKER_INTERFACE} \
        --port {RUNNER_PORT} \
        --controller-endpoint {CONTROLLER_HOST_AND_PORT} \
        --controller-host {IP_OF_THE_LOCAL_MACHINE}
    eend $?
}

stop() {
    ebegin "stopping airone runner"
    start-stop-daemon --stop \
        --exec /usr/bin/airone-runner
        --pidfile /var/run/airone/runner.pid
    eend $?
}

status () {
    ebegin "checking status"
    wget http://localhost:8080/statistics/generic
    eend $?
}
```

Reboot the machine.

## Running multiple VMs

To run multiple instances of the Runner, you can clone the VM, change the Linux hostname in `/etc/hostname` and edit the file `/etc/init.d/airone-runner` to match the configuration of the new machine and change the value of `--instance-id` parameter to uniquely identify the new instance.
