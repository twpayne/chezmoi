# `state` *subcommand* [*args*...]

Manipulate the persistent state.

## Subcommands

### `data` { id="data" }

Print the raw data in the persistent state.

### `delete` `--bucket=`*bucket* `--key`=*key* { id="delete" }

Delete a value from the persistent state.

### `delete-bucket` `--bucket=`*bucket* { id="delete-bucket" }

Delete a bucket from the persistent state.

### `dump` { id="dump" }

Generate a dump of the persistent state.

### `get` `--bucket=`*bucket* `--key=`*key* { id="get" }

Get a value from the persistent state.

### `get-bucket` `--bucket=`*bucket* { id="get-bucket" }

Get a bucket from the persistent state.

### `reset` { id="reset" }

Reset the persistent state.

### `set` `--bucket=`*bucket* `--key=`*key* `--value=`*value* { id="set" }

Set a value from the persistent state

## Examples

```sh
chezmoi state data
chezmoi state delete --bucket=$BUCKET --key=$KEY
chezmoi state delete-bucket --bucket=$BUCKET
chezmoi state dump
chezmoi state get --bucket=$BUCKET --key=$KEY
chezmoi state get-bucket --bucket=$BUCKET
chezmoi state set --bucket=$BUCKET --key=$KEY --value=$VALUE
chezmoi state reset
```
