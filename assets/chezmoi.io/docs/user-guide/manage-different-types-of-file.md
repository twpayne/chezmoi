# Manage different types of file

## Have chezmoi create a directory, but ignore its contents

If you want chezmoi to create a directory, but ignore its contents, say `~/src`,
first run:

```sh
mkdir -p $(chezmoi source-path)/src
```

This creates the directory in the source state, which means that chezmoi will
create it (if it does not already exist) when you run [`chezmoi
apply`][apply-command].

However, as this is an empty directory it will be ignored by git. So, create a
file in the directory in the source state that will be seen by git (so git does
not ignore the directory) but ignored by chezmoi (so chezmoi does not include it
in the target state):

```sh
touch $(chezmoi source-path)/src/.keep
```

chezmoi automatically creates `.keep` files when you add an empty directory with
[`chezmoi add`][add-command].

## Ensure that a target is removed

Create a file called `.chezmoiremove` in the source directory containing a list
of patterns of files to remove. chezmoi will remove anything in the target
directory that matches the pattern. As this command is potentially dangerous,
you should run chezmoi in verbose, dry-run mode beforehand to see what would be
removed:

```sh
chezmoi apply --dry-run --verbose
```

`.chezmoiremove` is interpreted as a template, so you can remove different files
on different machines. Negative matches (patterns prefixed with a `!`) or
targets listed in `.chezmoiignore` will never be removed.

## Manage part, but not all, of a file

chezmoi, by default, manages whole files, but there are two ways to manage just
parts of a file.

Firstly, a `modify_` script receives the current contents of the file on the
standard input and chezmoi reads the target contents of the file from the
script's standard output. This can be used to change parts of a file, for
example using `sed`.

!!! tip "Modifying a temporary file"

    If you need random access to the file to modify it, then you can write
    standard input to a temporary file, modify the temporary file, and then
    write the temporary file to the standard output, for example:

    ```sh
    #!/bin/sh
    tempfile="$(mktemp)"
    trap 'rm -rf "${tempfile}"' EXIT
    cat > "${tempfile}"
    # modify ${tempfile}
    cat "${tempfile}"
    ```

!!! note

    If the file does not exist then the standard input to the `modify_` script
    will be empty and it is the script's responsibility to write a complete
    file to the standard output.

`modify_` scripts that contain the string `chezmoi:modify-template` will have all lines
containing that string removed, and the rest of the file will be interpreted as a template.
The template is executed with the current contents of the file passed as `.chezmoi.stdin`,
and the result of the template execution becomes the new contents of the file.

!!! example

    To replace the string `old` with `new` in a file while leaving the rest of
    the file unchanged, use the modify script:

    ```text
    {{- /* chezmoi:modify-template */ -}}
    {{- .chezmoi.stdin | replaceAllRegex "old" "new" }}
    ```

    To set individual values in JSON, JSONC, TOML, and YAML files you can use
    the `setValueAtPath` template function, for example:

    ```text
    {{- /* chezmoi:modify-template */ -}}
    {{ fromJson .chezmoi.stdin | setValueAtPath "key.nestedKey" "value" | toPrettyJson }}
    ```

!!! warning

    Modify templates **must not** have a `.tmpl` extension.

Secondly, if only a small part of the file changes then consider using a
template to re-generate the full contents of the file from the current state.
For example, Kubernetes configurations include a current context that can be
substituted with:

```title="~/.local/share/chezmoi/dot_kube/config.tmpl"
current-context: {{ output "kubectl" "config" "current-context" | trim }}
```

!!! tip "Managing `.ini` files"

    For managing `.ini` files with a mix of settings and state (such as KDE
    `.ini` files containing recently used files or window positions), consider
    using [`chezmoi_modify_manager`][chezmoi_modify_manager].

## Manage a file's permissions, but not its contents

chezmoi's `create_` attributes allows you to tell chezmoi to create a file if it
does not already exist. chezmoi, however, will apply any permission changes from
the `executable_`, `private_`, and `readonly_` attributes. This can be used to
control a file's permissions without altering its contents.

For example, if you want to ensure that `~/.kube/config` always has permissions
600 then if you create an empty file called `dot_kube/private_config` in your
source state, chezmoi will ensure `~/.kube/config`'s permissions are 0600 when
you run `chezmoi apply` without changing its contents.

This approach does have the downside that chezmoi will create the file if it
does not already exist. If you only want `chezmoi apply` to set a file's
permissions if it already exists and not create the file otherwise, you can use
a `run_` script. For example, create a file in your source state called
`run_set_kube_config_permissions.sh` containing:

```bash
#!/bin/sh

FILE="$HOME/.kube/config"
if [ -f "$FILE" ]; then
    if [ "$(stat -c %a "$FILE")" != "600" ] ; then
        chmod 600 "$FILE"
    fi
fi
```

## Handle configuration files which are externally modified

Some programs modify their configuration files. When you next run
`chezmoi apply`, any modifications made by the program will be lost.

You can make specific changes to a file using a [`modify_`
script][modify-script], and specifically a `modify_` template.

Here is worked example for Visual Studio Code's `settings.json` on Linux.

Add VSCode's `settings.json` to chezmoi and make it a `modify_` script:

```sh
chezmoi add ~/.config/Code/User/settings.json
chezmoi chattr +modify ~/.config/Code/User/settings.json
```

Edit the `modify_` script:

```sh
chezmoi edit ~/.config/Code/User/settings.json
```

and replace the contents with

```text
{{- /* chezmoi:modify-template */ -}}
{{- .chezmoi.stdin | default "{}" | parseJsonc | patchJsonc `[
        { "op": "add", "path": "/terminal.integrated.fontFamily", "value": "FiraCode Nerd Font Mono" },
    ]` | formatJsonc -}}
```

Change the contents of the patch to your preferences using the [RFC
6902][rfc6902] format.

Now, when you run `chezmoi apply`, `chezmoi diff`, or `chezmoi status`, chezmoi
will patch `settings.json` with the explicit changes you list.

For KDE `.ini` files, consider using
[chezmoi_modify_manager][chezmoi_modify_manager].

## Populate `~/.ssh/authorized_keys` with your public SSH keys from GitHub

chezmoi can retrieve your public SSH keys from GitHub, which can be useful for
populating your `~/.ssh/authorized_keys`. Put the following in your
`~/.local/share/chezmoi/dot_ssh/authorized_keys.tmpl`:

```text
{{ range gitHubKeys "$YOUR_GITHUB_USERNAME" -}}
{{   .Key }}
{{ end -}}
```

[chezmoi_modify_manager]: https://github.com/VorpalBlade/chezmoi_modify_manager
[add-command]: /reference/commands/add.md
[apply-command]: /reference/commands/apply.md
[modify-script]: /reference/target-types.md#modify-file
[rfc6902]: https://www.rfc-editor.org/rfc/rfc6902.html
