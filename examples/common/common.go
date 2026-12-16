// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/moov-io/base"
	customers "github.com/moov-io/customers/pkg/client"
	"github.com/moov-io/customers/pkg/validator"
	"github.com/moov-io/paygate/pkg/client"
)

// Common functions and values for reuse between PayGate go examples
var (
	HttpClient = &http.Client{
		Timeout: 10 * time.Second,
	}

	Organization = "moov"
	RequestID    = base.ID()

	TeachersFCU = "221475786"
	ChaseCO     = "102001017"
)

func CreateCustomer(first, last, email string) (*customers.Customer, error) {
	params := &customers.CreateCustomer{
		FirstName: first,
		LastName:  last,
		Type:      customers.CUSTOMERTYPE_INDIVIDUAL,
		Email:     email,
	}
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(params); err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "http://localhost:8087/customers", &body)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	req.Header.Add("x-organization", Organization)
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	defer resp.Body.Close()

	var cust customers.Customer
	if err := json.NewDecoder(resp.Body).Decode(&cust); err != nil {
		return nil, err
	}
	return &cust, err
}

func ApproveCustomer(customer *customers.Customer) (*customers.Customer, error) {
	jsonData := map[string]string{"status": "verified"}
	url := "http://localhost:8087/customers/" + customer.CustomerID + "/status"
	jsonValue, err := json.Marshal(jsonData)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonValue))
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	req.Header.Add("x-organization", Organization)
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	defer resp.Body.Close()
	var cust customers.Customer
	if err := json.NewDecoder(resp.Body).Decode(&cust); err != nil {
		return nil, err
	}
	return &cust, err
}

func CreateAccount(customer *customers.Customer, accountNumber, routingNumber, acctType string) (*customers.Account, error) {
	jsonData := map[string]string{"holderName": "John Doe", "accountNumber": accountNumber, "routingNumber": routingNumber, "type": acctType}
	url := "http://localhost:8087/customers/" + customer.CustomerID + "/accounts"
	jsonValue, err := json.Marshal(jsonData)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonValue))
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	req.Header.Add("x-organization", Organization)
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to create account")
	}

	var acct customers.Account
	if err := json.NewDecoder(resp.Body).Decode(&acct); err != nil {
		return nil, err
	}
	return &acct, err
}

func ApproveAccount(customer *customers.Customer, account *customers.Account) (bool, error) {
	jsonData := map[string]string{"status": "validated"}
	url := "http://localhost:8087/customers/" + customer.CustomerID + "/accounts/" + account.AccountID + "/status"
	jsonValue, err := json.Marshal(jsonData)
	if err != nil {
		return false, err
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonValue))
	if err != nil {
		return false, err
	}
	req.Header.Add("x-organization", Organization)
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return true, err
	}
	return false, err
}

func InitiateMicroDeposits(customer *customers.Customer, account *customers.Account) (string, error) {
	params := &customers.InitAccountValidationRequest{
		Strategy: "micro-deposits",
		Vendor:   "moov",
	}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(params); err != nil {
		return "", err
	}
	url := "http://localhost:8087/customers/" + customer.CustomerID + "/accounts/" + account.AccountID + "/validations"
	req, err := http.NewRequest("POST", url, &body)
	if err != nil {
		return "", err
	}
	req.Header.Add("x-organization", Organization)
	fmt.Printf("X-Organization=%q\n", req.Header.Get("X-Organization"))
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		bs, _ := ioutil.ReadAll(resp.Body)
		fmt.Println(string(bs))
		return "", errors.New("micro deposits failed")
	}

	var response customers.CompleteAccountValidationResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	return response.ValidationID, nil
}

func GetMicroDeposits(account *customers.Account) (*client.MicroDeposits, error) {
	req, err := http.NewRequest("GET", "http://localhost:8082/accounts/"+account.AccountID+"/micro-deposits", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("x-organization", Organization)
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	jsonVal, err := getJSONResponse(resp)
	var microDeposits client.MicroDeposits
	if err := json.Unmarshal([]byte(jsonVal), &microDeposits); err != nil {
		return nil, err
	}
	return &microDeposits, err
}

func MakeTransfer(sourceCustomer *customers.Customer, sourceCustomerAccount *customers.Account, destCustomer *customers.Customer, destCustomerAccount *customers.Account) (*client.Transfer, error) {
	var jsonData = map[string]interface{}{
		"amount": map[string]interface{}{
			"currency": "USD",
			"value":    125,
		},
		"source": map[string]string{
			"customerID": sourceCustomer.CustomerID,
			"accountID":  sourceCustomerAccount.AccountID,
		},
		"destination": map[string]string{
			"customerID": destCustomer.CustomerID,
			"accountID":  destCustomerAccount.AccountID,
		},
		"description": "test transfer",
	}

	jsonValue, err := json.Marshal(jsonData)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "http://localhost:8082/transfers", bytes.NewBuffer(jsonValue))
	if err != nil {
		return nil, err
	}
	req.Header.Add("x-organization", Organization)
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	jsonVal, err := getJSONResponse(resp)
	if err != nil {
		return nil, err
	}
	var transfer client.Transfer
	if err := json.Unmarshal([]byte(jsonVal), &transfer); err != nil {
		return nil, err
	}
	return &transfer, err
}

func GetTransfer(transferId string) (*client.Transfer, error) {
	req, err := http.NewRequest("GET", "http://localhost:8082/transfers/"+transferId, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("x-organization", Organization)
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	jsonVal, err := getJSONResponse(resp)
	var transfer client.Transfer
	if err := json.Unmarshal([]byte(jsonVal), &transfer); err != nil {
		return nil, err
	}
	return &transfer, err
}

func GetCustomerAccounts(customer *customers.Customer) ([]*customers.Account, error) {
	req, err := http.NewRequest("GET", "http://localhost:8087/customers/"+customer.CustomerID+"/accounts", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("x-organization", Organization)
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	jsonVal, err := getJSONResponse(resp)
	var accounts []*customers.Account
	if err := json.Unmarshal([]byte(jsonVal), &accounts); err != nil {
		return nil, err
	}
	return accounts, err
}

func VerifyMicroDeposits(customer *customers.Customer, account *customers.Account, validationID string, microDeposits *client.MicroDeposits) (bool, error) {
	params := &customers.CompleteAccountValidationRequest{
		VendorRequest: validator.VendorRequest{
			"micro-deposits": microDeposits.Amounts,
		},
	}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(params); err != nil {
		return false, err
	}

	url := "http://localhost:8087/customers/" + customer.CustomerID + "/accounts/" + account.AccountID + "/validations/" + validationID
	req, err := http.NewRequest("PUT", url, &body)
	if err != nil {
		return false, err
	}
	req.Header.Add("x-organization", Organization)
	req.Header.Add("x-request-id", RequestID)
	resp, err := HttpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		bs, _ := ioutil.ReadAll(resp.Body)
		return false, fmt.Errorf("verify micro-deposits failed: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(bs)))
	}
	return true, nil
}

func TriggerCutOff() (bool, error) {
	var body bytes.Buffer
	url := "http://localhost:9092/trigger-cutoff"
	req, err := http.NewRequest("PUT", url, &body)
	if err != nil {
		return false, err
	}
	resp, err := HttpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200, nil
}

// WaitUntilProcessed triggers cutoff processing until the transfer is marked
// processed or the timeout expires. A single trigger can race the merge step
// and leave the transfer pending, so we retry after a short wait.
func WaitUntilProcessed(transferID string, timeout time.Duration) (*client.Transfer, error) {
	deadline := time.Now().Add(timeout)
	var last *client.Transfer
	for {
		if _, err := TriggerCutOff(); err != nil {
			return last, err
		}
		xfer, err := GetTransfer(transferID)
		if err != nil {
			return last, err
		}
		last = xfer
		if xfer.Status == client.PROCESSED {
			return xfer, nil
		}
		if time.Now().After(deadline) {
			return xfer, fmt.Errorf("transfer %s still %s after waiting %s", transferID, xfer.Status, timeout)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func PrintServerFiles(path string) {
	infos, err := filepath.Glob(filepath.Join(path, "*.ach"))
	if err != nil {
		panic(err)
	}
	for i := range infos {
		fmt.Println(infos[i])
	}
}

func getJSONResponse(response *http.Response) (string, error) {
	bodyBytes, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	return string(bodyBytes), nil
}
