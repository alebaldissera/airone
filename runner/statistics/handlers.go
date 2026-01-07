package statistics

import (
	"encoding/json"
	"net/http"
)

func GetStatisticsHandler(res http.ResponseWriter, req *http.Request) {
	stats := GetStatistics()

	out, err := json.Marshal(stats)

	if err != nil {
		res.WriteHeader(500)
		res.Write([]byte("Internal server error"))
		return
	}

	res.WriteHeader(200)
	res.Write(out)
}
