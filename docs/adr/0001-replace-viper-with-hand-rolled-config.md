# Replace Viper with a hand-rolled config loader

`spf13/viper` was removed and replaced with a small config loader (`internal/cli/config.go`) that reads a YAML file with `gopkg.in/yaml.v3`, applies `STEAM_*` environment variables, then applies explicitly-set cobra persistent flags. Viper's remote config support (etcd, consul, gRPC, cloud.google.com) added 80+ transitive dependencies that we have no use for. The replacement is ~120 lines and covers the full priority chain (flags > env > file) without any of those deps.

## Considered Options

- **Keep Viper, pin an older version** — still carries the full transitive tree; no benefit.
- **Use a Viper fork without remote support** — no maintained fork exists.
- **Hand-rolled loader** — chosen: ~120 lines, zero new dependencies (yaml.v3 was already indirect), covers all required features.

## Consequences

`viper.Set()` and `viper.WriteConfigAs()` used in the login flow are replaced by direct mutation of the package-level `cfg` struct and a `writeConfig()` function. Tests that previously used `viper.Set("key", val)` now assign `cfg.FieldName = val` directly.
