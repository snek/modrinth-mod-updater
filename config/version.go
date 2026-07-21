package config

import (
	"fmt"
	"log/slog"

	"modrinth-mod-updater/fabricmeta"
)

func resolveMinecraftVersion(config *Config) error {
	mc, source, err := fabricmeta.ResolveGameVersion(config.MinecraftDir, config.MinecraftVersion)
	if err != nil {
		return fmt.Errorf("resolve minecraft version: %w", err)
	}
	config.MinecraftVersion = mc

	// MINECRAFT_LOADER is the Modrinth loader id (fabric, forge, quilt, …).
	// .minecraft-versions.json "loader" is the Fabric loader semver (e.g. 0.19.2), not this field.
	slog.Info("Resolved Minecraft version", "version", mc, "loader", config.MinecraftLoader, "source", source)
	return nil
}
