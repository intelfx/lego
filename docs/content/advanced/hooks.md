---
title: 'Hooks'
date: 2019-03-03T16:39:46+01:00
draft: false
weight: 3
---

This section describes how to use hooks.

<!--more-->

There are three hooks available:

| Hook                                                     | When it runs                                                                         |
|----------------------------------------------------------|--------------------------------------------------------------------------------------|
| [pre-hook]({{% ref "advanced/hooks/#pre-hook" %}})       | Before the certificate is created or renewed (only if a change will actually happen) |
| [deploy-hook]({{% ref "advanced/hooks/#deploy-hook" %}}) | After the certificate is successfully created or renewed                             |
| [post-hook]({{% ref "advanced/hooks/#post-hook" %}})     | After the operation completes, regardless of outcome                                 |

Don't hesitate to share your hook scripts with [the community](https://github.com/go-acme/lego/discussions/categories/ideas).

## Pre-Hook

This hook is executed, before the creation or the renewal, in cases where a certificate will be effectively created/renewed.

{{< tabs groupid="usage-examples" >}}
{{% tab title="Classic Way" %}}

Execute the following command:

```bash
lego run -d 'example.com' --pre-hook='./my-pre-hook.sh'
```

{{% /tab %}}
{{% tab title="With a Configuration File" %}}

Define the following section in your `.lego.yaml` file:

```yaml
hooks:
  pre:
    command:
      run: './my-pre-hook.sh'
      arguments:
        - 'argument 1'
        - 'argument 2'
```

{{% callout style="info" title="Deprecation Notice" %}}
Defining `command` as a string (`command: './my-hook.sh arg1 arg2'`) is deprecated:
the string is split on spaces, so arguments containing spaces are not supported.
{{% /callout %}}

{{% /tab %}}
{{< /tabs >}}

## Deploy-Hook

This hook is executed after the successful creation or the renewal of a certificate.

{{< tabs groupid="usage-examples" >}}
{{% tab title="Classic Way" %}}

Execute the following command:

```bash
lego run -d 'example.com' --deploy-hook='./my-deploy-hook.sh'
```

{{% /tab %}}
{{% tab title="With a Configuration File" %}}

Define the following section in your `.lego.yaml` file:

```yaml
hooks:
  deploy:
    command:
      run: './my-deploy-hook.sh'
      arguments:
        - 'argument 1'
        - 'argument 2'
```

{{% callout style="info" title="Deprecation Notice" %}}
Defining `command` as a string (`command: './my-hook.sh arg1 arg2'`) is deprecated:
the string is split on spaces, so arguments containing spaces are not supported.
{{% /callout %}}

{{% /tab %}}
{{< /tabs >}}

By default, the deploy hooks are only run when the certificate is created or renewed.
To also run them when the certificate is not due for renewal (e.g. after changing the deploy hooks), use `--deploy-force`:

{{< tabs groupid="usage-examples" >}}
{{% tab title="Classic Way" %}}

```bash
lego run -d 'example.com' --deploy-hook='./my-deploy-hook.sh' --deploy-force
```

{{% /tab %}}
{{% tab title="With a Configuration File" %}}

```bash
lego --config .lego.yaml --deploy-force
```

The [deferred hook scripts]({{% ref "advanced/hooks/#deferred-hook-scripts" %}}) are recorded instead of being run, as usual.

{{% /tab %}}
{{< /tabs >}}

In this case, the pre-hooks and the post-hooks are not run.

## Post-Hook

This hook is executed, after the creation or the renewal, in cases where a certificate is created/renewed, regardless of whether any errors occurred.

{{< tabs groupid="usage-examples" >}}
{{% tab title="Classic Way" %}}

Execute the following command:

```bash
lego run -d 'example.com' --post-hook='./my-post-hook.sh'
```

{{% /tab %}}
{{% tab title="With a Configuration File" %}}

Define the following section in your `.lego.yaml` file:

```yaml
hooks:
  post:
    command:
      run: './my-post-hook.sh'
      arguments:
        - 'argument 1'
        - 'argument 2'
```

{{% callout style="info" title="Deprecation Notice" %}}
Defining `command` as a string (`command: './my-hook.sh arg1 arg2'`) is deprecated:
the string is split on spaces, so arguments containing spaces are not supported.
{{% /callout %}}

{{% /tab %}}
{{< /tabs >}}

## Hook Failures

A failure of a pre-hook or a deploy-hook stops lego, and the remaining certificates of the configuration file are not processed.

With `--keep-going-hooks` (or `LEGO_KEEP_GOING_HOOKS=true`), the remaining certificates are processed after a hook failure, and lego exits with an error at the end:

```bash
lego --config .lego.yaml --keep-going-hooks
```

The certificate with the failure is handled as without `--keep-going-hooks`:

- After a pre-hook failure, the certificate is not obtained or renewed.
- After a deploy-hook failure, the next deploy-hooks of the certificate are not run.

## Hook Scripts

{{% notice note %}}
Hook scripts are only available with a configuration file.
{{% /notice %}}

Each certificate can reference named hook scripts for each stage (`pre`, `deploy`, `post`).
They are run after the global hook of the same stage, in the order of the list.

Pre-hooks and deploy-hooks stop at the first failure.
All post-hooks are run, even if some of them fail.

A hook script is either a command with its arguments (`argv`), or a shell script (`script`) run with `/bin/sh -c`.
The name of the hook script is passed to the shell as `$0`.

```yaml
hookScripts:
  reload:
    argv:
      - systemctl
      - reload
      - '{{ .Vars.unit }}'
  push:
    script: |
      scp "$LEGO_HOOK_CERT_PATH" "$LEGO_HOOK_CERT_KEY_PATH" "$LEGO_HOOK_VAR_HOST:/etc/ssl/"
      ssh "$LEGO_HOOK_VAR_HOST" systemctl reload "$LEGO_HOOK_VAR_UNIT"

certificates:
  web:
    challenge: http-01
    domains:
      - example.com
    hooks:
      vars:
        unit: nginx
      deploy:
        - reload
        - name: push
          vars:
            host: edge1.example.com
        - name: push
          vars:
            host: edge2.example.com
```

### Variables

The variables are defined in the following places, from the lowest to the highest priority:

1. `hookVars`: the variables passed to all the hook scripts.
2. `hookScripts.*.vars`: the default variables of a hook script.
3. `certificates.*.hooks.vars`: the variables of a certificate, passed to all its hook scripts.
4. `certificates.*.hooks.*[].vars`: the variables of a reference to a hook script.

A variable defined with a higher priority overrides a variable of the same name defined with a lower priority.

```yaml
hookVars:
  user: deploy

hookScripts:
  push:
    script: |
      scp "$LEGO_HOOK_CERT_PATH" "$LEGO_HOOK_VAR_USER@$LEGO_HOOK_VAR_HOST:$LEGO_HOOK_VAR_DIR/"
    vars:
      dir: /etc/ssl

certificates:
  web:
    challenge: http-01
    domains:
      - example.com
    hooks:
      vars:
        dir: /etc/nginx/ssl
      deploy:
        # user=deploy, dir=/etc/nginx/ssl, host=edge1.example.com
        - name: push
          vars:
            host: edge1.example.com
```

The variables are passed to the hooks as environment variables named `LEGO_HOOK_VAR_<NAME>`, where `<NAME>` is the variable name in uppercase.
The global hooks also receive the variables of the certificate, but not the variables of `hookVars` and of the hook scripts.

### Templates

The elements of `argv` and the `script` are rendered with [Go templates](https://pkg.go.dev/text/template).
The following data is available:

| Template field        | Environment variable equivalent  |
|-----------------------|----------------------------------|
| `.Account.ID`         | `LEGO_HOOK_ACCOUNT_ID`           |
| `.Account.Email`      | `LEGO_HOOK_ACCOUNT_EMAIL`        |
| `.Account.Server`     | `LEGO_HOOK_ACCOUNT_SERVER`       |
| `.Cert.Name`          | `LEGO_HOOK_CERT_NAME`            |
| `.Cert.NameSanitized` | `LEGO_HOOK_CERT_NAME_SANITIZED`  |
| `.Cert.KeyType`       | `LEGO_HOOK_CERT_KEY_TYPE`        |
| `.Cert.Domains`       | `LEGO_HOOK_CERT_DOMAINS` (list)  |
| `.Cert.Path`          | `LEGO_HOOK_CERT_PATH`            |
| `.Cert.KeyPath`       | `LEGO_HOOK_CERT_KEY_PATH`        |
| `.Cert.IssuerPath`    | `LEGO_HOOK_ISSUER_CERT_PATH`     |
| `.Cert.PEMPath`       | `LEGO_HOOK_CERT_PEM_PATH`        |
| `.Cert.PFXPath`       | `LEGO_HOOK_CERT_PFX_PATH`        |
| `.Vars.<name>`        | `LEGO_HOOK_VAR_<NAME>`           |

The paths are empty in the pre-hooks.
Using an undefined variable is an error.

The [Sprig](https://masterminds.github.io/sprig/) functions are available,
and `shq` quotes a value (or each element of a list) for a POSIX shell:

```yaml
hookScripts:
  push:
    script: |
      for host in {{ splitList "," .Vars.hosts | shq }}; do
        scp {{ .Cert.Path | shq }} "$host:/etc/ssl/"
      done
```

{{% notice tip %}}
Inside a `script`, prefer the environment variables (e.g. `"$LEGO_HOOK_VAR_HOST"`) to the template fields.
The value of a quoted environment variable is never interpreted by the shell,
whereas a template field must be quoted with `shq` (the Sprig functions `quote` and `squote` are not safe for the shell).
{{% /notice %}}

### Deferred Hook Scripts

A deferred hook script is not run when the certificate is obtained or renewed.
Instead, a reference to the hook script is recorded in the file `deferred-hooks.jsonl` of the storage directory,
and the recorded hook scripts are run later by `lego hooks run`.

Therefore, lego can obtain the certificates with reduced privileges,
and only the hook scripts that need them (e.g. to reload a service) are run with full privileges.

```yaml
hookScripts:
  reload:
    argv:
      - systemctl
      - reload
      - '{{ .Vars.unit }}'
    deferred: true
```

Deferred hook scripts are only allowed in the `deploy` stage.

`lego hooks run` reads and removes the file, then runs the referenced hook scripts.
For each certificate, they are run in the order of the `deploy` list, and the first failure stops the remaining ones.
The failed hook scripts are not recorded again.
With `--keep`, the file is not removed (e.g. to debug the deferred hook scripts).

Only the references are read from the file.
The hook scripts, the variables, and the metadata (account, domains, key type, paths) are taken from the configuration file.
A reference that does not match a deferred hook script of the certificate is reported as an error and is not run.
The global hooks and the hook scripts that are not deferred are not run by `lego hooks run`.

For example, with systemd (the `+` prefix runs the command with full privileges):

```ini
[Service]
Type=oneshot
User=lego
Group=lego
ExecStart=/usr/bin/lego --config /etc/lego/lego.yml
ExecStart=+/usr/bin/lego hooks run --config /etc/lego/lego.yml
```

If the first command fails, systemd does not run the second one.
In this case, the recorded references are kept, and they are run by the next `lego hooks run`.

{{% notice warning %}}
The configuration file must not be writable by the user that runs lego with reduced privileges.
For this reason, `lego hooks run` requires `--config` (or `LEGO_CONFIG`), and does not search the configuration file in the current directory.

The certificate files are written by the user that runs lego with reduced privileges.
Therefore, the deferred hook scripts must treat these files as untrusted input: for example, they can be replaced by symbolic links.
{{% /notice %}}

## Environment Variables

Some details are passed through environment variables to help you with your hooks:

| Environment Variable            | Description                                          |
|---------------------------------|------------------------------------------------------|
| `LEGO_HOOK_ACCOUNT_ID`          | The account ID.                                      |
| `LEGO_HOOK_ACCOUNT_EMAIL`       | The account email (if available).                    |
| `LEGO_HOOK_ACCOUNT_SERVER`      | The server related to the account.                   |
| `LEGO_HOOK_CERT_NAME`           | The name/ID of the certificate.                      |
| `LEGO_HOOK_CERT_NAME_SANITIZED` | The sanitized name/ID of the certificate.            |
| `LEGO_HOOK_CERT_KEY_TYPE`       | The type of the certificate key.                     |
| `LEGO_HOOK_CERT_DOMAINS`        | The domains of the certificate.                      |
| `LEGO_HOOK_CERT_PATH`           | The path of the certificate.                         |
| `LEGO_HOOK_CERT_KEY_PATH`       | The path of the certificate key.                     |
| `LEGO_HOOK_ISSUER_CERT_PATH`    | The path of the issuer certificate.                  |
| `LEGO_HOOK_CERT_PEM_PATH`       | (only with `--pem`) The path to the PEM certificate. |
| `LEGO_HOOK_CERT_PFX_PATH`       | (only with `--pfx`) The path to the PFX certificate. |
| `LEGO_HOOK_VAR_<NAME>`          | (only with hook variables) The value of a variable.  |

## Use Case

A typical use case is distributing the certificate for other services and reload them if necessary.
Since many programs understand PEM-formatted TLS certificates, it is relatively simple to use certificates for more than a web server.

This example script installs the new certificate for a mail server and reloads it.
Beware: this is just a starting point, error checking is omitted for brevity.

```bash
#!/bin/bash

# copy certificates to a directory controlled by Postfix
postfix_cert_dir="/etc/postfix/certificates"

# our Postfix server only handles mail for @example.com domain
if [ "$LEGO_HOOK_CERT_NAME" = "example.com" ]; then
  install -u postfix -g postfix -m 0644 "$LEGO_HOOK_CERT_PATH" "$postfix_cert_dir"
  install -u postfix -g postfix -m 0640 "$LEGO_HOOK_CERT_KEY_PATH"  "$postfix_cert_dir"

  systemctl reload postfix@-service
fi
```

Don't hesitate to share your hook scripts with [the community](https://github.com/go-acme/lego/discussions/categories/ideas).

## Notes

The hooks must be a system-executable: binary or script with a proper shebang (e.g. `#!/bin/bash` and `chmod +x my-hook.sh`).

There is neither subshell nor shell interpretation.
The `argv` of the [hook scripts]({{% ref "advanced/hooks/#hook-scripts" %}}) is not interpreted by a shell either.

The hooks run in the same environment as lego, augmented with `LEGO_HOOK_*` variables.

Both `stdout` and `stderr` used by the hooks are merged into a single pipe.
The output is read line by line and printed to lego's own `stdout`.

If the hook exits with a non-zero code (or times out), lego will surface it as a failure.
