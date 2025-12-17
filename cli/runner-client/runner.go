package runnerclient

import (
	"encoding/json"
	"errors"
	"fmt"

	runnerfunctionsummary "github.com/alebaldissera/airone/shared-types/runner-function-summary"

	"net/http"
	"time"
)

func CheckConnection(endpoint string) error {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	res, err := client.Get(endpoint + "/statistics/generic")
	if err != nil {
		return err
	}

	if res.StatusCode == 200 {
		return nil
	}

	fmt.Println(res.StatusCode)
	fmt.Println(res.Body)

	return errors.New("unable to connect to the runner")
}

func GetSummary(endpoint string) (error, *runnerfunctionsummary.Summary) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	res, err := client.Get(endpoint + "/statistics/generic")
	if err != nil {
		return err, nil
	}

	if res.StatusCode == 200 {
		summary := &runnerfunctionsummary.Summary{}

		decoder := json.NewDecoder(res.Body)
		err = decoder.Decode(summary)

		if err != nil {
			return err, nil
		}

		return nil, summary
	}

	fmt.Println(res.StatusCode)
	fmt.Println(res.Body)

	return errors.New("unable to connect to the runner"), nil
}
