# Pterodactyl

A tool to assist Terraform provider developers in documentation generation.

It aims to be extensively customizable while exposing 3 built-in templates to get started.

## Disclaimer

This tool was initially built to manage documentation for the [AzureRM](https://github.com/hashicorp/terraform-provider-azurerm) and [AzureAD](https://github.com/hashicorp/terraform-provider-azuread) Terraform providers, it is therefore heavily influenced by the documentation requirements of those providers, which differs significantly from the [tfplugindocs](https://github.com/hashicorp/terraform-plugin-docs) CLI.

While this tool does provide a built-in `tfplugindocs` template, it is not a 1:1 match (yet?), and migrating to this tool from `tfplugindocs` would not be a straight swap.

This tool is also not finished by any means, it probably contains a number of bugs, and provides no stability guarantees. Treat any version update as a potential breaking change.
