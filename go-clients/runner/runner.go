package runner

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	invokefunction "github.com/alebaldissera/airone/shared-types/invoke-function"
	runnerfunctionsummary "github.com/alebaldissera/airone/shared-types/runner-function-summary"

	"net/http"
	"time"
)

var client = &http.Client{
	Timeout: 30 * time.Second,
}

func GetEndpoint(host string, port int32) string {
	return fmt.Sprintf("http://%s:%d", host, port)
}

func CheckConnection(endpoint string) error {
	res, err := client.Get(endpoint + "/statistics/generic")
	if err != nil {
		return err
	}

	if res.StatusCode == 200 {
		return nil
	}

	return errors.New("unable to connect to the runner")
}

func GetSummary(endpoint string) (error, *runnerfunctionsummary.Summary) {
	res, err := client.Get(endpoint + "/statistics/generic")
	if err != nil {
		return err, nil
	}

	if res.StatusCode == 200 {
		var summary runnerfunctionsummary.Summary

		decoder := json.NewDecoder(res.Body)
		err = decoder.Decode(&summary)

		if err != nil {
			return err, nil
		}

		return nil, &summary
	}

	fmt.Println(res.StatusCode)
	fmt.Println(res.Body)

	return errors.New("unable to connect to the runner"), nil
}

func InvokeFunction(endpoint, name, image, payload string, timeout int) (error, string) {
	body := invokefunction.InvokeBody{
		Payload:         payload,
		FunctionName:    name,
		ContainerImage:  image,
		FunctionTimeout: int32(timeout),
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	err := enc.Encode(body)

	if err != nil {
		return err, ""
	}

	res, err := client.Post(endpoint+"/functions/invoke", "application/json", &buf)

	if err != nil {
		return err, ""
	}

	if res.StatusCode != 200 {
		return fmt.Errorf("Unable to launch the function. Status code: %d", res.StatusCode), ""
	}

	outBuf, err := io.ReadAll(res.Body)
	return err, string(outBuf)
}
