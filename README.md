# Airone

<img src="logo.jpeg" alt="drawing" width="200"/>

Airone (heron in italian) is a lightweight, self-hosted FaaS (Function as a service) platform written in Go.

Project main goals:

- Lightweight software
- High availability
- Distribution
- Easy deployment
- Single node or multi node deployment

Inspired by AWS Lambda and Cloudflare Workers with the dream of self-hosting.

> By a thinker for thinkers.

## A brief explanation of the structure of the system

The system is composed by a set of independent components that has a singole responsibility:

- Runner handle the function execution.
- Registry handle the function building process and the distribution to runners.
- Load Balancer handle the distribution of the workload and act as a reverse proxy for the Registry
- Monitoring collects data form the other components, I used Grafana products to handle this part.
- CLI to interact with the system.
- Event Connector handle the interaction with events.

## Technologies involved

Here a more or less exhausting list of technologies involved:

- GO
- Typescript
- Docker
- QEMU (I need VMs to create a decent testing environment, the go to OS is Alpine Linux to save resources)
- HTTP/2 and SSE

### Why Docker containers?

I evaluated using different technologies such as LXC, conventional VMs and Micro-VMs. This is the outcome of my evaluations:

|**Technology**|Evaluation|
|---|---|
|**LXC**|Easy to build and distribute. May be slower to start do to the init system. Not really easy to setup a node to use LXC|
|**VMs**|Really slow to start, they require advanced techniques to have a fast cold start. Quite complicated to bundle the VM with the user function.|
|**Micro-VMs**|Quite hard to setup. Near zero documentation. Only Firecracker is a mature Micro-VM hypervisor.|

On the other hand, Docker containers are:
- Well known by the community.
- Easy to build images.
- Easy to distribute images.
- Provide a stable and advanced interface to isolate the user code form the system.
- Easy to setup.
- Optionally there are different runtimes that adds functionality and a more isolation to containers.

I do not exclude to change my mind on Docker containers in the future or to support multiple isolation techniques.

## Repository management

Here a brief explanation of the repository management:

- [Conventional commits.](https://www.conventionalcommits.org/en/v1.0.0/)
- GitFlow for branch management.
- Pull Requests merged with Squash to avoid messy repo history a rebase is required before merging.

Here the folder structure:

- `cli`: contains the main source code for the CLI.
- `docs`: contains the main documentation, will be deployed as GitHub Pages on release.
- `event-connector`: contains the main software of the event connector.
- `examples`: contains a set of example functions.
- `infrastructure`: contains a subfolder for each set of infrastructure required to run the software.
- `load-balancer`: contains the main source of the load balancer.
- `registry`: contains the main source of the registry and function builder.
- `runner`: contains the main source of the runner.
- `runtime`: contains all the supported runtimes, there is a subfolder for each supported language.

## Contributions

You are free to contribute to this project, as my first project let use this process (take it as progression over perfection):

- Open an Issue to discuss about the new feature, changes or whatever contribution.
- Open a feature or fix branch.
- You are free to work as you want on your branch.
- Open a pull request to merge into `develop` your changes.
- After the pull request is approved, perform a rebase and then squash and merge.

What I expect to see on your pull request:
- Brief description of you work.
- List of eventual breaking changes.
- List of new features.
- Comments on important code.
- Eventual important documentation.

# Why is Airone born?

I really like thinkering and experimenting with self-hosted services and I find that there is a lack in self-hosted and as a devops and backend developer I really like using and experimenting with serverless technologies like AWS Lambda and Cloudflare Workers. Also I would use my private servers more efficiently by running softwares only when needed and not having heavy servers running 24/7.

Also in October 2025 I started the course of Runtimes for Concurrency and Distribution at the University of Padua that require a project to pass the exam. This is the main reason why I started the development of this project.

## Learning outcomes

As a didactic projects, I have some expected didactic outcome from this project:

- concurrency and distribution of state and workload;
- learning Go;
- inter-process communications;
- advanced Docker;
- (optional) monorepo management and tool;

# About the name

I really like having an animal mascotte for this project like other open source projects. So I looked at different animals that may have some connection with the project goals but Krill was already picked.
So I started looking at symbols given to animals by different cultures. Airone seems the best choice since there is no relevant projects with this name and there are some meaning correlated like birds flock correlated to distribution of functions and the elegance of the heron itself. Also Airone is made by two english words: air and one, so it should be easy to spell for non italian people.
