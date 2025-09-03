package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io/ioutil"
	"math/rand"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// scenario data type to unmarshal scenario json
type scenarios struct {
	Scenarios []struct {
		RequestType    string        `json:"request_type"`
		URLParams      urlParameters `json:"urlParams"`
		WaitSeconds    int           `json:"wait_seconds"`
		ExtData        externalData  `json:"extData"`
		Request        interface{}   `json:"requestPayload"`
		Response       interface{}   `json:"responsePayload"`
		ExpectedStatus int           `json:"response_status"`
	} `json:"scenarios"`
}

// data types to hold response and external data mapping
type externalData map[string]string
type responceMap map[string]interface{}
type urlParameters map[string]string

// sysTime to generate invocation time stamp
func sysTime(offset int) string {
	t := time.Now()
	t = t.Add(time.Duration(offset) * time.Second)
	dateTimeZone := t.Format(time.RFC3339)
	return dateTimeZone
}

// getScenarioFromInput parse scenarios json
func getScenarioFromInput(inputJSON string) scenarios {
	scen := scenarios{}
	f, err := ioutil.ReadFile(inputJSON)
	if err != nil {
		LogError.Println("getScenarioFromInput - Error opening config json file, ", inputJSON)
		os.Exit(1)
	}
	err = json.Unmarshal([]byte(f), &scen)
	if err != nil {
		LogError.Println("getScenarioFromInput - Error in config json file, ", err)
		os.Exit(1)
	}
	return scen
}

// prepareScenarioExtData
func prepareScenarioExtData(extCsvData []string, scenarioRef externalData, retMap externalData) bool {
	for key, element := range scenarioRef {
		matchExtCsv, _ := regexp.MatchString("extCsvData", element)
		if matchExtCsv {
			re := regexp.MustCompile("[0-9]+")
			index := re.FindAllString(element, 1)
			i, _ := strconv.Atoi(index[0])
			retMap[key] = extCsvData[i]
		}
		matchSysTime, _ := regexp.MatchString("sysTime", element)
		if matchSysTime {
			re := regexp.MustCompile("[-0-9]+")
			offset := re.FindAllString(element, 1)
			i, _ := strconv.Atoi(offset[0])
			retMap[key] = sysTime(i)
		}

	}
	return true
}

// generate random AlhaNumeric string
func genRandomAlhaNumeric() string {
	seededRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	bs := make([]byte, 18)
	for i := range bs {
		bs[i] = chars[seededRand.Intn(len(chars))]
	}
	return string(bs)
}

// get puid from request payload
func getPuidFromRequest(payload string, requestType string) string {
	var puid string
	payloadMap := make(map[string]interface{})
	err := json.Unmarshal([]byte(payload), &payloadMap)
	if err != nil {
		LogError.Println("getPuidFromRequest - json.Unmarshal([]byte(payload), &payloadMap)", err)
	}
	if strings.Contains(requestType, "charging_") {
		puid = payloadMap["subscriberIdentifier"].(string)
		if _, ok := payloadMap["subscriberIdentifier"]; ok {
			puid = payloadMap["subscriberIdentifier"].(string)
		}
	} else if strings.Contains(requestType, "policy_") {
		if _, ok := payloadMap["supi"]; ok {
			puid = payloadMap["supi"].(string)
		}
	}
	return puid
}

// getCahrgingURLToHgw url for charging requests
func getCahrgingURLToHgw(config configuration, extData externalData, requestType string) string {
	var url string
	switch requestType {
	case "charging_initiate":
		url = fmt.Sprintf("%s%s", config.Server, config.Charging)
		LogDebug.Println("getCahrgingURLToHgw - charging_initiate - url -", url)
	case "charging_update":
		sid, ok := extData["iSessionId"]
		if !ok {
			sid = genRandomAlhaNumeric()
		}
		url = fmt.Sprintf("%s%s/%s/update", config.Server, config.Charging, sid)
		LogDebug.Println("getCahrgingURLToHgw - charging_update - url -", url)
	case "charging_terminate":
		sid, ok := extData["iSessionId"]
		if !ok {
			sid = genRandomAlhaNumeric()
		}
		url = fmt.Sprintf("%s%s/%s/release", config.Server, config.Charging, sid)
		LogDebug.Println("getCahrgingURLToHgw - charging_terminate - url -", url)
	default:
		LogError.Println("Invalid request type", requestType)
		os.Exit(1)
	}
	return url
}

// getPolicyURLToHgw for policy subscription requests
func getPolicyURLToHgw(config configuration, puid string, requestType string) string {
	var url string
	// trim imsi- and msisdn- from puid
	//puid = strings.TrimPrefix(puid, "imsi-")
	//puid = strings.TrimPrefix(puid, "msisdn-")
	switch requestType {
	case "policy_initiate":
		url = fmt.Sprintf("%s%s", config.Server, config.Policy)
		LogDebug.Println("getPolicyURLToHgw - policy_initiate - url -", url)
	case "policy_update":
		url = fmt.Sprintf("%s%s/%s", config.Server, config.Policy, puid)
		LogDebug.Println("getPolicyURLToHgw - policy_update - url -", url)
	case "policy_terminate":
		url = fmt.Sprintf("%s%s/%s", config.Server, config.Policy, puid)
		LogDebug.Println("getPolicyURLToHgw - policy_terminate - url -", url)
	default:
		LogError.Println("Invalid request type", requestType)
		os.Exit(1)
	}
	return url
}

// getBalanceQueryURLToHgw for balance query requests
func getBalanceQueryURLToHgw(config configuration, urlParms urlParameters, extCsvData []string) string {
	var url string

	// updating urlParams
	for key, element := range urlParms {
		matchExtCsv, _ := regexp.MatchString("extCsvData", element)
		if matchExtCsv {
			re := regexp.MustCompile("[0-9]+")
			index := re.FindAllString(element, 1)
			i, _ := strconv.Atoi(index[0])
			urlParms[key] = extCsvData[i]
		}
		matchSysTime, _ := regexp.MatchString("sysTime", element)
		if matchSysTime {
			re := regexp.MustCompile("[-0-9]+")
			offset := re.FindAllString(element, 1)
			i, _ := strconv.Atoi(offset[0])
			urlParms[key] = sysTime(i)
		}
	}

	// generate url with url parms
	url = fmt.Sprintf("%s%s?", config.Server, config.Balance)
	for key, val := range urlParms {
		url = fmt.Sprintf("%s%s=%s&", url, key, val)
	}
	url = strings.TrimSuffix(url, "&")
	return url
}

// getGenericURL
func getGenericURL(config configuration, urlParms urlParameters, extCsvData []string) string {
	var url string

	// updating urlParams
	for key, element := range urlParms {
		matchExtCsv, _ := regexp.MatchString("extCsvData", element)
		if matchExtCsv {
			re := regexp.MustCompile("[0-9]+")
			index := re.FindAllString(element, 1)
			i, _ := strconv.Atoi(index[0])
			urlParms[key] = extCsvData[i]
		}
		matchSysTime, _ := regexp.MatchString("sysTime", element)
		if matchSysTime {
			re := regexp.MustCompile("[-0-9]+")
			offset := re.FindAllString(element, 1)
			i, _ := strconv.Atoi(offset[0])
			urlParms[key] = sysTime(i)
		}
	}

	// generate url with url parms
	url = fmt.Sprintf("%s%s?", config.Server, config.Generic)
	for key, val := range urlParms {
		url = fmt.Sprintf("%s%s=%s&", url, key, val)
	}
	url = strings.TrimSuffix(url, "&")
	return url
}

// getHTTPMethod
func getHTTPMethod(requestType string) string {
	switch requestType {
	case "charging_initiate":
		return "POST"
	case "charging_update":
		return "POST"
	case "charging_terminate":
		return "POST"
	case "policy_initiate":
		return "POST"
	case "policy_update":
		return "PUT"
	case "policy_terminate":
		return "DELETE"
	case "generic_put":
		return "PUT"
	case "generic_post":
		return "POST"
	case "generic_delete":
		return "DELETE"
	default:
		return "GET"
	}
}

// generate request payload from template
func getPayloadRendered(payloadTemplate interface{}, extData externalData) string {
	payloadRendered := ""
	byteBuffer := bytes.Buffer{}
	newTemplate := template.New("payload")
	jsonData, err0 := json.Marshal(payloadTemplate)
	if err0 != nil {
		LogError.Println("getPayloadRendered - json.Marshal(payloadTemplate) failed ERROR: ", payloadTemplate, err0)
		os.Exit(1)
	}
	parseTemplate, err := newTemplate.Parse(fmt.Sprintf("%v", string(jsonData)))
	if err != nil {
		LogError.Println("getPayloadRendered - Template parsing failed ERROR: ", string(jsonData), err)
		os.Exit(1)
	}
	err1 := parseTemplate.Execute(&byteBuffer, extData)
	if err1 != nil {
		LogError.Println("getPayloadRendered - Execute: ", err1)
		os.Exit(1)
	}
	payloadRendered = byteBuffer.String()
	return payloadRendered
}

// findActualKeyVal []interface
func findActualKeyValSlice(searchKey string, actual responceMap) interface{} {
	for key, val := range actual {
		if key == searchKey {
			return val
		}
	}
	return nil
}

// findActualKeyVal map[string]interface{}
func findActualKeyValMap(searchKey string, actual responceMap) map[string]interface{} {
	for key, val := range actual {
		if key == searchKey {
			return val.(map[string]interface{})
		}
	}
	return nil
}

// interface to slice
func interfaceToSlice(inInterface interface{}) []interface{} {
	var sliceReturn []interface{}
	rv := reflect.ValueOf(inInterface)
	if rv.Kind() == reflect.Slice {
		for i := 0; i < rv.Len(); i++ {
			sliceReturn = append(sliceReturn, rv.Index(i).Interface())
		}
	}
	return sliceReturn
}

//
func getMapPayloadStrings(response interface{}, root string) []string {
	var stringsReturn []string
	for key, val := range response.(map[string]interface{}) {
		if key == "status_code" {
			continue
		}
		if "string" == fmt.Sprintf("%T", val) {
			str := fmt.Sprintf("%v=>%v=>%v", root, key, val)
			stringsReturn = append(stringsReturn, str)
		} else if "float64" == fmt.Sprintf("%T", val) {
			str := fmt.Sprintf("%v=>%v=>%d", root, key, val)
			stringsReturn = append(stringsReturn, str)
		} else if "[]interface {}" == fmt.Sprintf("%T", val) {
			var strs []string
			if root != "" {
				strs = getSlicePayloadString(val, fmt.Sprintf("%s=>%s", root, key))
			} else {
				strs = getSlicePayloadString(val, key)
			}
			for _, str := range strs {
				stringsReturn = append(stringsReturn, str)
			}
		} else if "map[string]interface {}" == fmt.Sprintf("%T", val) {
			var strs []string
			if root != "" {
				strs = getMapPayloadStrings(val, fmt.Sprintf("%s=>%s", root, key))
			} else {
				strs = getMapPayloadStrings(val, key)
			}
			for _, str := range strs {
				stringsReturn = append(stringsReturn, str)
			}
		}
	}
	return stringsReturn
}

//
func getSlicePayloadString(response interface{}, root string) []string {
	var stringsReturn []string
	for _, element := range response.([]interface{}) {
		if "map[string]interface {}" == fmt.Sprintf("%T", element) {
			strs := getMapPayloadStrings(element, root)
			for _, str := range strs {
				stringsReturn = append(stringsReturn, str)
			}
		}
	}
	return stringsReturn
}

// find matching element in struct
func findMatchingElement(eElement interface{}, aElementSlice interface{}) interface{} {
	LogDebug.Printf("eElement - %T, %+v\n", eElement, eElement)
	LogDebug.Printf("aElementSlice - %T, %+v\n", aElementSlice, aElementSlice)
	eStrs := getMapPayloadStrings(eElement.(map[string]interface{}), "")
	for _, aElement := range aElementSlice.([]interface{}) {
		aStrs := getMapPayloadStrings(aElement, "")
		var expectedKeys int
		var validatedKayes int
		for _, eStr := range eStrs {
			expectedKeys++
			for _, aStr := range aStrs {
				if eStr == aStr {
					validatedKayes++
				}
			}
		}
		if expectedKeys == validatedKayes {
			LogInfo.Printf("findMatchingElement - for expected element\n\t %v, \nfound maching one\n\t %v\n",
				eElement, aElement)
			return aElement
		}
	}
	return nil
}

// validate response
func validateResponse(actual responceMap, expected responceMap, root string) bool {
	LogDebug.Println("Actual:", actual)
	LogDebug.Println("expected:", expected)
	var validation = true
	for key, val := range expected {
		if key == "status_code" {
			continue
		}
		// for hadling value type []interface {}
		if "[]interface {}" == fmt.Sprintf("%T", val) {
			actualVal := findActualKeyValSlice(key, actual)
			expectedSlice, _ := val.([]interface{})
			actualSlice, _ := actualVal.([]interface{})
			LogDebug.Printf("validateResponse - []if{} - expected: %T, %+v \n", expectedSlice, expectedSlice)
			LogDebug.Printf("validateResponse - []if{} - actualVal: %T, %+v \n", actualSlice, actualSlice)
			if actualVal != nil {
				for _, eVal := range expectedSlice {
					aVal := findMatchingElement(eVal, actualSlice)
					if aVal == nil && eVal != nil {
						LogError.Printf("validateResponse - No matching block found in response for %v\n", eVal)
						return false
					}
					var newActual, newExpected responceMap
					if "map[string]interface {}" == fmt.Sprintf("%T", eVal) &&
						"map[string]interface {}" == fmt.Sprintf("%T", aVal) {
						newActual = aVal.(map[string]interface{})
						newExpected = eVal.(map[string]interface{})
					}
					if validateResponse(newActual, newExpected, "") {
						continue
					} else {
						LogError.Printf("validateResponse - failed to validate expected block for %v\n", eVal)
						return false
					}
				}
			} else {
				LogError.Printf("validateResponse - expeccted: %v => %v not found in response \n", key, val)
				return false
			}
			// for hadling value type map[string]interface {}
		} else if "map[string]interface {}" == fmt.Sprintf("%T", val) {
			actualVal := findActualKeyValMap(key, actual)
			if actualVal != nil {
				var newActual, newExpected responceMap
				LogDebug.Printf("validateResponse - map[][] - expected - %T - %v", val, val)
				LogDebug.Printf("validateResponse - map[][] - newActual - %T - %v", newActual, newActual)
				if "map[string]interface {}" == fmt.Sprintf("%T", val) &&
					"map[string]interface {}" == fmt.Sprintf("%T", actualVal) {
					newActual = actualVal
					newExpected = val.(map[string]interface{})
					if validateResponse(newActual, newExpected, "") {
						LogInfo.Printf("validateResponse - Block, %v validation complted \n", key)
					}
				}
			} else {
				LogError.Printf("validateResponse - expeccted: %v => %v not found in response \n", key, val)
				return false
			}
			// for key value comparision
		} else {
			if expected[key] == actual[key] {
				LogInfo.Printf("validateResponse - cmp success: %v => actual: %v expected: %v\n", key, actual[key], val)
			} else {
				LogError.Printf("validateResponse - expeccted: %v => %v \n", key, val)
				LogError.Printf("validateResponse - actual: %v => %v \n", key, actual[key])
				return false
			}
		}

	}
	return validation
}
