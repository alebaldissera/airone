# Setting up a VMs

The official virtual machine environment is based on Alpine Linux. My setup is based on QEMU with KVM as backend and managed through Virtual Machine Manager.
Each VM has a default configuration of 1 core, 1Gi of RAM and 4Gi of storage. The network is the defaut NAT device. Since the VMs are just a testing environent, I use directly the `root` user.

VMs are used to simulate a distributed system with completely different machines and Docker instances.

Feel free to customize the size of the VM to match your needs.

The default packages installed are:

- SSH
- Docker
- Docker compose

You can install them with:

```bash
apk add openssh docker docker-cli-compose
rc-update add docker default
service docker start
addgroup ${USER} docker
rc-update add sshd default
reboot
```

Then edit the file at `/etc/ssh/sshd_config` by removing the `#` at the following line:

```
#PermitRootLogin yes
```
