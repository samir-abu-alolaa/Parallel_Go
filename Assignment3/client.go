package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

var URL = "http://localhost:3000/kvs/"

// Put sends a PUT request to store a key-value pair
func Put(key, value string) error {
	url := URL + key
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer([]byte(value)))
	if err != nil {
		return err
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Println("PUT status:", resp.StatusCode)
	return nil
}

// Get sends a GET request to fetch the value for a key
func Get(key string) (string, error) {
	url := URL + key
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return "", fmt.Errorf("key not found")
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// Delete sends a DELETE request to remove a key
func Delete(key string) error {

	url := URL + key
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	fmt.Println("DELETE status:", resp.StatusCode)
	return nil
}

func main() {

	fmt.Println("Testing client...")
	// Test PUT
	if err := Put("foo", "bar"); err != nil {
		fmt.Println("PUT failed:", err)
	}
	if err := Put("Mo", "bar"); err != nil {
		fmt.Println("PUT failed:", err)
	}

	// Test GET
	value, err := Get("foo")
	if err != nil {
		fmt.Println("GET failed:", err)
	} else {
		fmt.Println("GET value:", value)
	}
	// Test DELETE
	if err := Delete("foo"); err != nil {
		fmt.Println("DELETE failed:", err)
	}
	// Test GET again to confirm deletion
	value, err = Get("foo")
	if err != nil {
		fmt.Println("GET after delete (expected error):", err)
	} else {
		fmt.Println("GET after delete (unexpected value):", value)
	}
}
