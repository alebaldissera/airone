package controllerclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	runnermanifest "github.com/alebaldissera/airone/shared-types/runner-manifest"
)

var client = &http.Client{
	Timeout: 30 * time.Second,
}

func ListControllerRunners(endpoint string) ([]runnermanifest.RunnerManifest, error) {
	response, err := client.Get(fmt.Sprintf("%s/runners", endpoint))
	if err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(response.Body)
	var runners []runnermanifest.RunnerManifest = nil
	err = decoder.Decode(&runners)

	return runners, err
}

func AddRunnerToController(controllerEndpoint string, runner runnermanifest.RunnerManifestBase) error {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)

	if err := encoder.Encode(runner); err != nil {
		return err
	}

	response, err := client.Post(controllerEndpoint+"/runners", "application/json", &buf)
	if err != nil {
		return err
	}

	if response.StatusCode/100 != 2 {
		outbuffer, _ := io.ReadAll(response.Body)
		return errors.New(string(outbuffer))
	}

	return nil
}

func RemoveRunnerFromController(endpoint string, id string) error {
	response, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/runners/%s", endpoint, id), &bytes.Buffer{})

	if err != nil {
		return err
	}

	if response.Response.StatusCode == 204 {
		return nil
	}

	body, _ := io.ReadAll(response.Body)

	return errors.New(string(body))
}
