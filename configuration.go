package main

import (
	"encoding/csv"
	"encoding/json"
	"io/ioutil"
	"os"
)

// Data type for configuration
type configuration struct {
	Server    string `json:"server"`
	Protocol  string `json:"protocol"`
	CallRate  int    `json:"call_rate"`
	NoOfCalls int    `json:"num_calls"`
	ExtData   string `json:"external_data"`
	Charging  string `json:"charging_endpoint"`
	Policy    string `json:"policy_endpoint"`
	Balance   string `json:"balancequery_endpoint"`
	Ucr       string `json:"ucr"`
	Generic   string `json:"generic_endpoint"`
}

// Two dimenatioanl array data type
type extDataType [][]string

// Unmarshal config json to configuration struct
func getConfigFromInput(inputJSON string) configuration {
	config := configuration{}
	f, err := ioutil.ReadFile(inputJSON)
	if err != nil {
		LogError.Println("getConfigFromInput - Error opening config json file, ", inputJSON)
		os.Exit(1)
	}
	err = json.Unmarshal([]byte(f), &config)
	if err != nil {
		LogError.Println("getConfigFromInput - Error in config json file, ", err)
		os.Exit(1)
	}
	return config
}

// From csv file to two dimenatioanl array
func readExtData(filePath string) extDataType {
	f, err := os.Open(filePath)
	if err != nil {
		LogError.Println("readExtData - Unable to read input file ", filePath, err)
		os.Exit(1)
	}
	defer f.Close()

	csvReader := csv.NewReader(f)
	records, err := csvReader.ReadAll()
	if err != nil {
		LogError.Println("readExtData - Unable to parse file as CSV for ", filePath, err)
		os.Exit(1)
	}

	return records
}

// extDataIteration for call, if the number of calls are more than
func (d extDataType) forIteration(iteration int) []string {
	dataLen := len(d)
	if iteration < dataLen {
		return d[iteration]
	}
	return d[dataLen-1]
}
