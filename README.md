# Bandcamp for cliamp

Install this standalone WebAssembly provider with a cliamp build that supports external Wasm providers. The repository includes `bandcamp.wasm`.

```sh
cliamp plugins install cliamp/provider-bandcamp
cliamp plugins setup bandcamp
cliamp --provider bandcamp
```

Use the Subsonic credentials from your Bandcamp fan settings. These differ from your account password. The URL defaults to the Bandcamp Subsonic API. Browse purchases, search and edit playlists.

## Configuration

Use `[plugins.bandcamp]` in `config.toml` for ordinary settings. `cliamp plugins setup bandcamp` puts secret values in the plugin credential store. Restart cliamp after setup.

| Key | Storage |
|---|---|
| `user` | Plugin config |
| `password` | Credential store |
| `url` | Plugin config |
| `browse_sort` | Plugin config |

The module requests these permissions: `provider`, `http`, `credentials`. Inspect `plugin.json` for all features.

## Build and test

Use Go 1.26.11 and the cliamp CLI. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./bandcamp.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update bandcamp`.

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).
