# umask

By default, chezmoi uses your current umask as set by your operating system and
shell. chezmoi only stores crude permissions in its source state, namely in the
`executable_`  and `private_` attributes, corresponding to the umasks of `0o111`
and `0o077` respectively.

For machine-specific control of umask, set the `umask` configuration variable in
chezmoi's configuration file.

!!! example

    <!-- example-formats -->
    ```toml title="~/.config/chezmoi/chezmoi.toml"
    umask = 0o22
    ```
    <!-- /example-formats -->
