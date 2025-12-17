package runnerclient

import (
	"errors"
	"fmt"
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

func GetSummary(endpoint string) error {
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
