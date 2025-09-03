package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/net/http2"
)

// ChfResponse for returning response data
type ChfResponse struct {
	chfURL             string
	responseCode       int
	responseHeader     http.Header
	responseBody       []byte
	clientProtoVersion string
}

// ChfClientH2C for h2c HTTP/2
func ChfClientH2C(url string, method string, data io.Reader, reqType string) ChfResponse {
	client := http.Client{
		Timeout: time.Second * 10,
		Transport: &http2.Transport{
			AllowHTTP: true,
			DialTLS: func(network, addr string, cfg *tls.Config) (net.Conn, error) {
				return net.Dial(network, addr)
			},
		},
	}

	req, err := http.NewRequest(method, url, data)
	if err != nil {
		log.Fatal(err)
	}
	if strings.Contains(reqType, "charging_") ||
		strings.Contains(reqType, "policy_") {
		req.Header.Set("Content-Type", "application/json")
	} else {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("accept", "application/json")
	}
	LogInfo.Printf("httpCall - request - header - %v\n", req.Header)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	client.CloseIdleConnections()
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	return ChfResponse{url, resp.StatusCode, resp.Header, body, resp.Proto}
}

// ChfClientH2 for h2 HTTPS/2
func ChfClientH2(url string, method string, data io.Reader, reqType string) ChfResponse {
	client := &http.Client{
		Timeout: time.Second * 10,
	}
	client.Transport = &http2.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}

	req, err := http.NewRequest(method, url, data)
	if err != nil {
		log.Fatal(err)
	}
	if strings.Contains(reqType, "charging_") ||
		strings.Contains(reqType, "policy_") {
		req.Header.Set("Content-Type", "application/json")
	} else {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("accept", "application/json")
	}
	LogInfo.Printf("httpCall - request - header - %v\n", req.Header)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	client.CloseIdleConnections()
	//defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	return ChfResponse{url, resp.StatusCode, resp.Header, body, resp.Proto}
}

// ChfClientHTTP for HTTP/1.1 client
func ChfClientHTTP(url string, method string, data io.Reader, reqType string) ChfResponse {
	client := &http.Client{
		Timeout: time.Second * 10,
	}

	req, err := http.NewRequest(method, url, data)
	if err != nil {
		log.Fatal(err)
	}
	if strings.Contains(reqType, "charging_") ||
		strings.Contains(reqType, "policy_") {
		req.Header.Set("Content-Type", "application/json")
	} else {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("accept", "application/json")
	}
	LogInfo.Printf("httpCall - request - header - %v\n", req.Header)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	client.CloseIdleConnections()
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	return ChfResponse{url, resp.StatusCode, resp.Header, body, resp.Proto}
}

// ChfClientHTTPS for HTTPS/1.1 client
func ChfClientHTTPS(url string, method string, data io.Reader, reqType string) ChfResponse {
	client := &http.Client{
		Timeout: time.Second * 10,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	req, err := http.NewRequest(method, url, data)
	if err != nil {
		log.Fatal(err)
	}
	if strings.Contains(reqType, "charging_") ||
		strings.Contains(reqType, "policy_") {
		req.Header.Set("Content-Type", "application/json")
	} else {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("accept", "application/json")
	}
	LogInfo.Printf("httpCall - request - header - %v\n", req.Header)
	resp, err := client.Do(req)
	fmt.Println(client.Transport)
	if err != nil {
		log.Fatal(err)
	}
	client.CloseIdleConnections()
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	return ChfResponse{url, resp.StatusCode, resp.Header, body, resp.Proto}
}

// sendRequest via the http client and return response to caller
func httpCall(protocal string, url string, method string, payload string, reqType string) ChfResponse {
	urlHTTP := "http://" + url
	urlHTTPS := "https://" + url
	rawIn := json.RawMessage(payload)
	jsonData, err := rawIn.MarshalJSON()
	if err != nil {
		LogError.Println("json.Marshal(payload) Error: ", err)
		os.Exit(1)
	}
	bsPayload := []byte(string(jsonData))
	chfResp := ChfResponse{}
	switch protocal {
	case "h1":
		LogInfo.Println("httpCall - h1")
		chfResp = ChfClientHTTP(urlHTTP, method, bytes.NewBuffer(bsPayload), reqType)
	case "h1s":
		LogInfo.Println("httpCall - h1s")
		chfResp = ChfClientHTTPS(urlHTTPS, method, bytes.NewBuffer(bsPayload), reqType)
	case "h2":
		LogInfo.Println("httpCall - h2")
		chfResp = ChfClientH2(urlHTTPS, method, bytes.NewBuffer(bsPayload), reqType)
	case "h2c":
		LogInfo.Println("httpCall - h2c")
		chfResp = ChfClientH2C(urlHTTP, method, bytes.NewBuffer(bsPayload), reqType)
	default:
		LogInfo.Println("httpCall - default h1")
		chfResp = ChfClientHTTP(urlHTTP, method, bytes.NewBuffer(bsPayload), reqType)
	}
	return chfResp
}
