# TODO

Lists some potential improvements, not a roadmap

## Features

- Resolve SDKv2 constraints set by built-in ValidateFuncs such as StringInSlice
- Add plugin functionality allowing providers to write and use their own code to provide additional context to templates
- Identity Schema generation and Import template improvement to cover import by ID (shell) vs by Identity (tf config)

## Flags / Config Options

- `ignore-deprecated` option to skip rendering deprecated resource's docs
- `ignore-deprecated-fields` option to skip rendering deprecated resource fields in docs
- `cache` option to generate a cache of provider contents to avoid gathering data each time generate runs (could be useful for developing/modifying custom provider templates)
- `version` pinning for ephemeral runner

## General

- Documentation!
- Clean up codebase, find and resolve TODO comments
- Remove local mod file logic once published