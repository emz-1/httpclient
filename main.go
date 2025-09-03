package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"
	"time"
)

// LogInfo exported for other go files
var LogInfo *log.Logger

// LogDebug exported for other go files
var LogDebug *log.Logger

// LogError exported for other go files
var LogError *log.Logger

// print help text

func main() {

	// cli flags
	confP := flag.String("conf", "", "\t -conf <path>/<configfile>.json")
	scenP := flag.String("scen", "", "\t -scen <path>/<scenarios>.json")
	logfP := flag.String("log", "", "\t -log <path>/<logfile>.log")
	urlP := flag.String("url", "", "\t -url host:port/ep...")
	debug := flag.Bool("debug", false, "\t -debug, when specified more info in log file")
	nolog := flag.Bool("nolog", false, "\t -nolog, when specified log will be written")
	nosid := flag.Bool("nosid", false, "\t -nosid, when specified session id will not be written to STDOUT")
	flag.Parse()

	// cli pointers to variables
	configFile := *confP
	scenarioFile := *scenP
	logFile := *logfP
	urlGiven := *urlP

	if *nolog && logFile == "" {
		logFile = "/dev/null"
	}

	// Help message
	if configFile == "" || scenarioFile == "" || logFile == "" {
		helpMessage := ` 
        Help message, follwing input params required
                -conf <path>/<config file>.json
                -scen <path>/<scenarios file>.json
                -log <path>/<logfile>.log
                -debug, optional if provided more info in log file
                -nolog, when log generation is not required
                -nosid, when specified session id will not be written to STDOUT
                -url, -url host:port/ep... when specified url generation from configuration will be skipped
		            `
		fmt.Println(helpMessage)
		os.Exit(1)
	}

	// logger define
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println(err)
	}
	defer f.Close()
	LogInfo = log.New(f, "INFO - ", log.LstdFlags)
	LogError = log.New(f, "ERROR - ", log.LstdFlags)
	LogDebug = log.New(f, "DEBUG - ", log.LstdFlags)
	if !*debug && !*nolog {
		LogDebug.SetOutput(ioutil.Discard)
	}
	/* 	if *nolog {
		LogInfo.SetOutput(ioutil.Discard)
		LogError.SetOutput(ioutil.Discard)
		LogDebug.SetOutput(ioutil.Discard)
	} */

	// define variables
	var (
		Configuration        configuration
		ExtCsvData           extDataType
		Scenarios            scenarios
		NoOfCalls            int
		CsvDataLen           int
		UseExtData           bool
		ExpctedResponseCode  int
		TotalScenarios       int
		PassedScenarios      int
		FailedScenarios      int
		url                  string
		method               string
		puid                 string
		WaitSeconds          int
		StatusCodeValidation bool
		ResponseValidation   bool
	)
	ScenarioData := make(map[string]string)

	// Check if config file exists and parse it
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		LogError.Println("Main - Error opening config json file, ", configFile, ", With error: ", err)
		os.Exit(1)
	}
	Configuration = getConfigFromInput(configFile)
	NoOfCalls = Configuration.NoOfCalls
	LogDebug.Printf("Main - Configuration %d => %+v\n", NoOfCalls, Configuration)

	// Check if external data file exists and read it
	if Configuration.ExtData != "" {
		if _, err := os.Stat(Configuration.ExtData); os.IsNotExist(err) {
			LogError.Println("Main - Unable to open external data csv file, ", Configuration.ExtData, ", With error: ", err)
			os.Exit(1)
		}
		ExtCsvData = readExtData(Configuration.ExtData)
		CsvDataLen = len(ExtCsvData)
		UseExtData = true
		LogInfo.Println(CsvDataLen, ExtCsvData)
	} else {
		UseExtData = false
		LogInfo.Println("Main - No external data required ")
	}

	// Check if scenario file exists and parse it
	if _, err := os.Stat(scenarioFile); os.IsNotExist(err) {
		LogError.Println("Main - Error opening scenario json file, ", scenarioFile, ", With error: ", err)
		os.Exit(1)
	}
	Scenarios = getScenarioFromInput(scenarioFile)
	LogDebug.Printf("Main - Scenarios %+v\n", Scenarios)

	// Iterate for number of calls as specified in config
	for i := 0; i < NoOfCalls; i++ {
		extData := []string{}
		if UseExtData {
			extData = ExtCsvData.forIteration(i)
		}

		for _, scenarioExec := range Scenarios.Scenarios {
			prepareScenarioExtData(extData, scenarioExec.ExtData, ScenarioData)
			LogInfo.Printf("Main - Prepared ScenarioData: %+v", ScenarioData)

			// Render Request & Expected response payloads
			requestPayload := getPayloadRendered(scenarioExec.Request, ScenarioData)
			//ResponseValidation = false
			//if len(scenarioExec.Response) != 0 {
			responsePayload := getPayloadRendered(scenarioExec.Response, ScenarioData)
			ResponseValidation = true
			//}

			// get puid, url & method for the scenario
			puid = getPuidFromRequest(requestPayload, scenarioExec.RequestType)
			if puid != "" {
				ScenarioData["PUID"] = puid
			}
			LogInfo.Printf("Main - Updated puid in ScenarioData: %+v", ScenarioData)

			if urlGiven == "" {
				if strings.Contains(scenarioExec.RequestType, "charging_") {
					url = getCahrgingURLToHgw(Configuration, ScenarioData, scenarioExec.RequestType)
				} else if strings.Contains(scenarioExec.RequestType, "policy_") {
					url = getPolicyURLToHgw(Configuration, ScenarioData["PUID"], scenarioExec.RequestType)
				} else if strings.Contains(scenarioExec.RequestType, "balance_query") {
					url = getBalanceQueryURLToHgw(Configuration, scenarioExec.URLParams, extData)
					LogInfo.Printf("Main - Balance query url - %v", url)
				} else if strings.Contains(scenarioExec.RequestType, "generic_") {
					url = getGenericURL(Configuration, scenarioExec.URLParams, extData)
					LogInfo.Printf("Main - Generic url - %v", url)
				}
			} else {
				url = urlGiven
			}

			method = getHTTPMethod(scenarioExec.RequestType)

			// Unmarshal expectedResponse to map
			var expectedResponse responceMap
			if err := json.Unmarshal([]byte(responsePayload), &expectedResponse); err != nil {
				LogError.Println("Main - Error json.Unmarshal([]byte(responsePayload), &expectedResponse) ", err)
				os.Exit(1)
			}

			// expected status code for the current scenario
			ExpctedResponseCode = scenarioExec.ExpectedStatus
			if ExpctedResponseCode > 0 {
				StatusCodeValidation = true
				LogInfo.Println("Main - expctedStatusCode:", ExpctedResponseCode)
			} else {
				StatusCodeValidation = false
				LogInfo.Println("Main - no expctedStatusCode, no response status validation:")
			}

			// Before httpCall wait if wait seinds defined
			WaitSeconds = scenarioExec.WaitSeconds
			if WaitSeconds > 0 {
				LogInfo.Printf("Main - WaitSeconds for %+v", WaitSeconds)
				time.Sleep(time.Duration(WaitSeconds) * time.Second)
			}

			// Http call and capture actual response
			LogInfo.Printf("Main - Request: \n\tMethod: %v\n\tProtocol: %v\n\tURL: %v\n\tPayload: %+v\n\n",
				method, Configuration.Protocol, url, requestPayload)
			response := httpCall(Configuration.Protocol, url, method, requestPayload, scenarioExec.RequestType)
			TotalScenarios++
			LogInfo.Printf("Main - Response: \n\tStatus code: %+v\n\tHeader: %v\n\tResonse: %v\n\tPtotocol: %v\n\n",
				response.responseCode, response.responseHeader, string(response.responseBody), response.clientProtoVersion)

			// update sessionId if exists
			headerLocation := response.responseHeader.Get("Location")
			headerLocationSplice := strings.Split(headerLocation, "/")
			if len(headerLocationSplice) > 3 {
				ScenarioData["iSessionId"] = headerLocationSplice[len(headerLocationSplice)-1]
				LogDebug.Printf("Main - Updated ScenarioData: %+v", ScenarioData)
			}

			// status code validation
			if StatusCodeValidation {
				if response.responseCode != ExpctedResponseCode {
					LogError.Printf("Main - Expected status code: %v, and Actual is %v", ExpctedResponseCode, response.responseCode)
					FailedScenarios++
					continue
				} else {
					LogInfo.Printf("Main - Expected status code: %v, and Actual is %v", ExpctedResponseCode, response.responseCode)
					LogInfo.Printf("Main - staus code validation success: %v\n", ExpctedResponseCode)
				}
			}

			// validate response if ResponseValidation
			if ResponseValidation {

				// get response map from response
				var actualResponse responceMap
				if strings.Contains(scenarioExec.RequestType, "charging_terminate") ||
					strings.Contains(scenarioExec.RequestType, "policy_terminate") {
					LogInfo.Println("Main - No reposnse body validation for,", scenarioExec.RequestType)
				} else {
					if err := json.Unmarshal(response.responseBody, &actualResponse); err != nil {
						LogError.Println("Main - Error json.Unmarshal(response.responseBody, &actualResponse) ", err)
						os.Exit(1)
					}
				}

				// response body validation
				if validateResponse(actualResponse, expectedResponse, "") {
					LogInfo.Println("Main - Response Validation Success")
					PassedScenarios++
				} else {
					LogError.Println("Main - Response Validation Failed")
					FailedScenarios++
				}
			} else {
				LogInfo.Println("Main - Validation on Response")
				PassedScenarios++
			}
		}
		// end of
		LogInfo.Printf(" *** Main - TotalScenarios: %v, Passed: %v, Failed: %v", TotalScenarios, PassedScenarios, FailedScenarios)
		if !*nosid {
			fmt.Print(ScenarioData["iSessionId"])
		}
		if FailedScenarios > 0 {
			os.Exit(1)
		}
	}
}
