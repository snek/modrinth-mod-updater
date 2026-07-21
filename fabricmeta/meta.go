package fabricmeta

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	MetaBase          = "https://meta.fabricmc.net/v2"
	VersionsFileName  = ".minecraft-versions.json"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

type gameVersion struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

type versionsFile struct {
	Minecraft string `json:"minecraft"`
	Loader    string `json:"loader"`
}

// VersionsFromFile reads minecraft/loader versions written by minecraft-updater.
func VersionsFromFile(dir string) (minecraft, loader string, ok bool) {
	path := filepath.Join(dir, VersionsFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", false
	}
	var vf versionsFile
	if err := json.Unmarshal(data, &vf); err != nil || vf.Minecraft == "" {
		return "", "", false
	}
	return vf.Minecraft, vf.Loader, true
}

// LatestStableGameVersion returns the first stable game version from Fabric Meta.
func LatestStableGameVersion() (string, error) {
	resp, err := httpClient.Get(MetaBase + "/versions/game")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("fabric meta /versions/game: %s (%s)", resp.Status, string(body))
	}

	var versions []gameVersion
	if err := json.NewDecoder(resp.Body).Decode(&versions); err != nil {
		return "", err
	}
	for _, v := range versions {
		if v.Stable {
			return v.Version, nil
		}
	}
	return "", fmt.Errorf("no stable game version found in Fabric Meta")
}

// ResolveGameVersion picks a Minecraft version: env override, versions file, then Fabric Meta.
func ResolveGameVersion(minecraftDir, envOverride string) (string, string, error) {
	if envOverride != "" {
		return envOverride, "environment variable MINECRAFT_VERSION", nil
	}
	if mc, _, ok := VersionsFromFile(minecraftDir); ok {
		return mc, VersionsFileName, nil
	}
	if mc, _, ok := VersionsFromFile("."); ok {
		return mc, VersionsFileName + " (cwd)", nil
	}
	v, err := LatestStableGameVersion()
	if err != nil {
		return "", "", err
	}
	return v, "Fabric Meta (latest stable)", nil
}
