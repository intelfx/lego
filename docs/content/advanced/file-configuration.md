---
title: "File Configuration"
date: 2019-03-03T16:39:46+01:00
draft: false
weight: 5
---

The configuration file is a way to simplify the management of multiple certificates.

<!--more-->

## Commands

The configuration file is used by the following commands:

- `lego`
- `lego certificates revoke`
- `lego certificates list`
- `lego accounts list`
- `lego archives list`
- `lego archives restore`

## File Location and Format

The configuration file is a YAML file named `.lego.yml` (or `.lego.yaml`) placed in the current working directory.
lego will automatically find and use it when present.

You can also pass a custom path with the `--config` flag.

## Command-Line Overrides

The following flags of `lego run` are also accepted by `lego`, and override the configuration of all the certificates:

| Flag                           | Overridden option                       |
|--------------------------------|-----------------------------------------|
| `--renew-days`                 | `renew.days`                            |
| `--reuse-key`                  | `renew.reuseKey`                        |
| `--no-random-sleep`            | `renew.disableRandomSleep`              |
| `--ari-disable`                | `renew.ari.disable`                     |
| `--ari-wait-to-renew-duration` | `renew.ari.waitToRenewDuration`         |
| `--renew-force`                | (none: renew even if not due)           |
| `--deploy-force`               | (none: run the deploy hooks if not due) |

The overrides are not saved in the configuration backup of the storage directory.
For example, to renew all the certificates immediately:

```bash
lego --config .lego.yml --renew-force --no-random-sleep
```

## Other Command-Line Options

To only process some of the certificates, pass their names with `--cert-name` (`-c`):

```bash
lego --config .lego.yml --cert-name example.com --cert-name example.org --deploy-force
```

The other certificates are not obtained or renewed, and their hooks are not run.
An unknown certificate name is an error.

A failure stops lego, and the remaining certificates are not processed.
To process them anyway, use:

- [`--keep-going-hooks`]({{% ref "advanced/hooks/#hook-failures" %}}) (or `LEGO_KEEP_GOING_HOOKS=true`) after a hook failure.
- `--keep-going-obtain` (or `LEGO_KEEP_GOING_OBTAIN=true`) after any other failure (e.g. to register an account, or to obtain or renew a certificate).

In both cases, lego exits with an error at the end.

```bash
lego --config .lego.yml --keep-going-hooks --keep-going-obtain
```

## Configuration File Structure

The configuration file is organized in a way that makes it easy to understand and modify.

The four main sections (`servers`, `accounts`, `challenges`, and `certificates`) are named maps:
each entry has a key (a name you choose) and a value (its configuration).

Certificates reference accounts and challenges by their name, and accounts reference servers by their name.

More information about the configuration file structure can be found in the [configuration file reference]({{% ref "references/ref-file" %}}).

## Smart Defaults

The configuration file applies a number of defaults to reduce verbosity:

| Setting                           | Description                                                                                                 |
|-----------------------------------|-------------------------------------------------------------------------------------------------------------|
| Storage                           | Defaults to `.lego` in the current directory.                                                               |
| Account server                    | Defaults to the Let's Encrypt production if not specified.                                                  |
| Certificate key type              | Inherits from its account if not specified.                                                                 |
| Certificate account               | If there is only one account defined, it is used automatically.                                             |
| Certificate challenge             | If there is only one challenge defined, it is used automatically.                                           |
| Certificate predefined challenges | `http-01`, `tls-alpn-01`, `dns-persist-01` can be used as a challenge name without dedicated configuration. |

This means the minimal configuration to obtain a certificate is just a certificate entry (and a challenge for DNS-01):

{{< tabs >}}
{{% tab title="HTTP-01" %}}

Minimal example for a certificate (Let's Encrypt).

```yaml
# .lego.yml
certificates:
  my-cert:
    challenge: http-01
    domains:
      - example.com
```

{{% /tab %}}
{{% tab title="TLS-ALPN-01" %}}

Minimal example for a certificate (Let's Encrypt).

```yaml
# .lego.yml
certificates:
  my-cert:
    challenge: tls-alpn-01
    domains:
      - example.com
```

{{% /tab %}}
{{% tab title="DNS-01" %}}

Minimal example for a wildcard certificate (Let's Encrypt and DNS-01 via Cloudflare).

```yaml
# .lego.yml
challenges:
  my-dns:
    dns:
      provider: cloudflare

certificates:
  my-cert:
    domains:
      - example.com
      - '*.example.com'
```

{{% /tab %}}
{{% tab title="DNS-PERSIST-01" %}}

Please read the dedicated [documentation]({{% ref "obtain/dnspersist01" %}}).

{{% /tab %}}
{{< /tabs >}}

## Archive Behavior

The configuration file drives lifecycle management:

- When a certificate entry is removed, its files are archived.
- When an account entry is removed, its files are archived.
- When a server entry is removed, the server and its related accounts are archived.
- Each time the configuration is processed, archives older than 30 days are automatically purged.

Archives can also be removed manually with the `lego archives purge` command.

More information about commands related to archives can be found in the [archives section]({{% ref "advanced/archives" %}}).
