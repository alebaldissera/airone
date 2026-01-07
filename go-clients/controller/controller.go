package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	runnerfunctionsummary "github.com/alebaldissera/airone/shared-types/runner-function-summary"
)

var client = &http.Client{
	Timeout: 30 * time.Second,
}

func PushWorkerStatistics(endpoint string, stats runnerfunctionsummary.Summary) error {
	url := fmt.Sprintf("http://%s/runners/feedback", endpoint)

	body, err := json.Marshal(stats)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	res, err := client.Do(req)

	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != 204 {
		return errors.New("unable to push metrics")
	}

	return nil
}
