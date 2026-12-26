# plugin-privilege

The capability type `privilege`: rights beyond those of an ordinary user.

## What it provides

- `type:privilege` — an entry of `need:` or `use:` that names the rights of the administrator.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  privilege: '@github.com/opencharly/plugin-privilege:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-privilege/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names it:

```yaml
formatter:
  description: Mounts disk images to change them.
  need:
    privilege:
      rootful: {}
```

- `rootful` is the only word: the deployment runs with the rights of the host's administrator. Nothing else in a node gives them, so every deployment without this entry runs as an ordinary user.
- Under `need:`, the deployment does not start on a host that cannot give them. Under `use:`, it then starts without them.
- A pod that runs containers itself needs no `privilege`: the type `isolation` with `userns: {}` and the type `device` with `fuse: {}` and `tun: {}` are enough.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-privilege/plugin-privilege/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
