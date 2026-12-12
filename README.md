# Bandcamp for cliamp

Install this standalone WebAssembly provider with a cliamp build that supports external Wasm providers. The repository includes `bandcamp.wasm`.

You install plugins at your own risk. Review the source and permissions before you approve a plugin.

```sh
cliamp plugins install cliamp/provider-bandcamp
cliamp setup bandcamp
cliamp --provider bandcamp
```

Use the Subsonic credentials from your Bandcamp fan settings. These differ from your account password. The URL defaults to the Bandcamp Subsonic API. Browse purchases, search and edit playlists.

## Configuration

Open `cliamp setup` and select **Bandcamp** under **Provider Plugins**. Press `Ctrl+S` to save. Press `p` to open the provider or `d` to make it your startup source.

Use `[plugins.bandcamp]` in `config.toml` for ordinary settings. `cliamp setup bandcamp` puts secret values in the plugin credential store. Restart cliamp after setup.

| Key | Storage |
|---|---|
| `user` | Plugin config |
| `password` | Credential store |
| `url` | Plugin config |
| `browse_sort` | Plugin config |

The module requests these permissions: `provider`, `http`, `credentials`. Inspect `plugin.json` for all features.

## Build and test

Use Go 1.26.11 and the cliamp CLI. `plugin.json` declares settings and permissions. The build embeds `setup.json` with the form hints and rules. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./bandcamp.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update bandcamp`.

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).
