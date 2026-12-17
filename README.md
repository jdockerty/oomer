# oomer

Simple application to force `OOMKilled` containers in Kubernetes. It allocates memory in 10MiB steps
until the kernel OOM killer terminates the container for exceeding its memory limit, so Kubernetes reports
the container's last state as `Terminated` with reason `OOMKilled`. The container is ~2MiB.

Exiting with code 137 is not enough to simulate this: Kubernetes reports that as reason `Error`, like any other
`SIGKILL` (for example after a failed liveness probe).

Without a memory limit, `oomer` stops after allocating 1GiB and exits with code 1.

This is used in conjunction with [`kubectl-oomd`](https://github.com/jdockerty/kubectl-oomd) for testing purposes.
