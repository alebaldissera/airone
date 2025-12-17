package cliconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"path"

	"github.com/alebaldissera/airone/cli/types"
	"github.com/fatih/color"
)

var Config types.Config

func GetDefaultConfigPath() (string, error) {
	homedir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return path.Join(homedir, ".airone/"), nil
}

func GetDefaultConfigFilePath() (string, error) {
	defaultPath, err := GetDefaultConfigPath()
	if err != nil {
		return "", err
	}
	return path.Join(defaultPath, "config.json"), nil
}

func ReadConfig() error {
	configPath, err := GetDefaultConfigFilePath()
	if err != nil {
		return err
	}

	file, err := os.Open(configPath)
	if err != nil {
		blue := color.New(color.FgBlue).SprintFunc()
		fmt.Println("Configuration file not found.\nRun:\n\n\t" + blue("airone config --init") + "\n\nto init the configuration file.")
		os.Exit(1)
	}
	defer file.Close()

	jDecoder := json.NewDecoder(file)
	err = jDecoder.Decode(&Config)

	return err
}

func SaveConfig() error {
	bytes, err := json.Marshal(Config)
	if err != nil {
		return err
	}

	configPath, err := GetDefaultConfigPath()
	if err != nil {
		return err
	}

	err = os.MkdirAll(configPath, 0777)
	if err != nil {
		color.Red("Unable to create the parent directory")
		return err
	}

	filePath, err := GetDefaultConfigFilePath()
	if err != nil {
		return err
	}

	err = os.WriteFile(filePath, bytes, 0777)
	if err != nil {
		color.Red("Unable to create the file")

		return err
	}
	return nil
}
