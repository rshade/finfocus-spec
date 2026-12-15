# Quickstart: Manifest, info, and config commands

The plugin binary built with `pluginsdk.Run` accepts three commands besides `serve` and `dry-run`.

## Print what the binary reports

```bash
./my-plugin info
```

Human-readable:

```bash
./my-plugin info --format=human
```

Secret settings show the key, the type, and the environment name. They do not show the default or the value currently in
the environment.

## Check the environment

```bash
API_TOKEN=secret ./my-plugin validate-config
```

A missing required setting fails the command and names the variable. The message does not contain the value you set.

## Write a manifest

Pass the fields the binary cannot know:

```bash
./my-plugin manifest \
  --author "Example Org" \
  --description "Estimates monthly cost for custom resources" \
  --installation-method binary \
  --license Apache-2.0 \
  --homepage https://example.com/plugin \
  --repository https://example.com/plugin \
  --output plugin.manifest.yaml
```

Author, description, and installation method can live in plugin metadata instead of flags: `manifest_author`,
`manifest_description`, and `manifest_installation_method`. License, homepage, repository, and download URL follow the
same order. A flag wins, then the template, then `manifest_license`, `manifest_homepage`, `manifest_repository`, and
`manifest_download_url`.

Or start from a template. Name, version, spec version, providers, capabilities, and methods are replaced by the binary.
Author, installation, license, homepage, and repository stay as the template wrote them unless a flag or metadata key
overrides them.

```bash
./my-plugin manifest --template plugin.template.yaml --output plugin.manifest.json
```

Stdout without `--output` is the document itself. `plugin.manifest.json` from a redirect is valid to validate with the
manifest schema.

## What does not change

```bash
./my-plugin
./my-plugin --port 50051
./my-plugin serve
```

Those still print only `PORT=<n>`.
