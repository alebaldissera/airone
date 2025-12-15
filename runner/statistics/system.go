package statistics

import (
	"bufio"
	"errors"
	"math"
	"os"
	"strconv"
	"strings"
)

func readMemStat() (float64, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return math.NaN(), err
	}
	defer file.Close()

	var free, total float64
	scanner := bufio.NewScanner(file)
	foundTotal, foundFree := false, false

	for scanner.Scan() && !(foundFree && foundTotal) {
		line := scanner.Text()
		fields := strings.Fields(line)

		if len(fields) >= 2 {
			key := fields[0]
			if value, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
				switch key {
				case "MemTotal:":
					total = float64(value)
					foundTotal = true
				case "MemAvailable:":
					free = float64(value)
					foundFree = true
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return math.NaN(), err
	}

	return 100 - free/total*100, nil
}

func readCPUStat() (float64, error) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return math.NaN(), err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "cpu ") {
			fields := strings.Fields(line)
			if len(fields) < 9 {
				return math.NaN(), errors.New("line format not compatibile")
			}

			user, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				return math.NaN(), err
			}

			nice, err := strconv.ParseUint(fields[2], 10, 64)
			if err != nil {
				return math.NaN(), err
			}

			sys, err := strconv.ParseUint(fields[3], 10, 64)
			if err != nil {
				return math.NaN(), err
			}

			idle, err := strconv.ParseUint(fields[4], 10, 64)
			if err != nil {
				return math.NaN(), err
			}

			iowait, err := strconv.ParseUint(fields[5], 10, 64)
			if err != nil {
				return math.NaN(), err
			}

			irq, err := strconv.ParseUint(fields[6], 10, 64)
			if err != nil {
				return math.NaN(), err
			}

			sirq, err := strconv.ParseUint(fields[7], 10, 64)
			if err != nil {
				return math.NaN(), err
			}

			steal, err := strconv.ParseUint(fields[8], 10, 64)
			if err != nil {
				return math.NaN(), err
			}

			total := user + nice + sys + idle + iowait + irq + sirq + steal
			free := iowait + idle

			return 100 - float64(free)/float64(total)*100, nil
		}
	}

	if err := scanner.Err(); err != nil {
		return math.NaN(), err
	}

	return math.NaN(), errors.New("unable to read CPU stat")
}
