package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/ini.v1"
)

type TargetEndpoint struct{ Prefix, Local string }

type Config struct {
	TargetDomain    string
	LocalDomain     string
	ConfigPath      string
	TargetEndpoints []TargetEndpoint
}

func (c *Config) Print() {
	fmt.Println("[Config]")
	fmt.Println("TargetDomain:", c.TargetDomain)
	fmt.Println("LocalDomain:", c.LocalDomain)
	fmt.Printf("ConfigPath: %s\n", c.ConfigPath)

	fmt.Println("\n[Endpoints]")
	for _, endpoint := range c.TargetEndpoints {
		fmt.Printf("  - Prefix: %s, Local: %s\n", endpoint.Prefix, endpoint.Local)
	}
	fmt.Println("\n[Logs]")
}

func LoadConfig() (*Config, error) {
	exepath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("failed to get executable path: %w", err)
	}
	configpath := strings.TrimSuffix(exepath, filepath.Ext(exepath)) + ".ini" // path/forwarder.ini

	cfgIni, err := ini.Load(configpath)
	if err != nil {
		return nil, err
	}

	sConfig := cfgIni.Section("Config")
	sEndpoints := cfgIni.Section("Endpoints")

	targetEndpoints := []TargetEndpoint{}
	for _, key := range sEndpoints.Keys() {
		targetEndpoints = append(targetEndpoints, TargetEndpoint{Prefix: key.Name(), Local: key.Value()})
	}

	config := &Config{
		TargetDomain:    sConfig.Key("target_domain").String(),
		LocalDomain:     sConfig.Key("local_domain").String(),
		ConfigPath:      configpath,
		TargetEndpoints: targetEndpoints,
	}

	if sConfig.Key("print_config").MustBool(false) {
		config.Print()
	}

	return config, nil
}

func GetPath(filename string) string {
	exepath, err := os.Executable()
	if err != nil {
		log.Fatal("Failed to get executable path:", err)
	}
	return filepath.Join(filepath.Dir(exepath), filename)
}
