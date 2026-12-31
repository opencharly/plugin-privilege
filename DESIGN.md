# DESIGN.md — plugin-privilege: the type `privilege`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the capability type `privilege`, which this repository serves. Its rules have ids of their own,
`D-PRIVILEGE-<n>`.

**D-PRIVILEGE-1 The capability type `privilege` is rights beyond those of an ordinary user, with one word:
`rootful`.** A node names it under `need:`, and the deployment does not start on a host that cannot give
them, or under `use:`, and it then starts without them. No other field, setting or default makes a
deployment privileged: a deployment is rootless unless something in its stack needs `privilege: rootful`.

**D-PRIVILEGE-2 A rootless deployment runs in its driver's rootless mode (a rootless engine, the user's own
hypervisor session, the user a `local` connects as), with the workload as the box's user.** A `rootful`
deployment runs with the rights of the host's administrator.

**D-PRIVILEGE-3 A pod that runs containers itself needs no `privilege`:** the type `isolation` with
`userns: {}` and the type `device` with `fuse: {}` and `tun: {}` are enough.

## Shapes

`schema/privilege.cue` holds `#PrivilegeType` with its `key`, `need` and `use`, and `_privilege`, the row of
the word `rootful`.
