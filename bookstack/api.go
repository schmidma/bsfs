package bookstack

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Client struct {
	baseURL     string
	tokenID     string
	tokenSecret string
	httpClient  *http.Client
}

func NewClient(baseURL, tokenID, tokenSecret string) *Client {
	return &Client{
		baseURL:     baseURL,
		tokenID:     tokenID,
		tokenSecret: tokenSecret,
		httpClient:  &http.Client{},
	}
}

func newGetRequest(client *Client, path string) (*http.Request, error) {
	requestURL := strings.TrimRight(client.baseURL, "/") + "/api/" + strings.TrimLeft(path, "/")
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Token %s:%s", client.tokenID, client.tokenSecret))
	return req, nil
}

func Get(client *Client, path string) (*http.Response, error) {
	req, err := newGetRequest(client, path)
	if err != nil {
		return nil, err
	}

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("recieved non-success status code %d", resp.StatusCode)
	}

	return resp, nil
}

func GetJSON[T any](client *Client, path string, result *T) error {
	resp, err := Get(client, path)
	if err != nil {
		return err
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

func GetList(client *Client, path string) (*ListResponse, error) {
	req, err := newGetRequest(client, path)
	if err != nil {
		return nil, err
	}

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("recieved non-success status code %d", resp.StatusCode)
	}

	list := &ListResponse{}
	err = GetJSON(client, path, list)
	return list, err
}

func GetAllEntities(client *Client, path string) ([]*Entity, error) {
	if strings.Contains(path, "?") {
		path += "&count=500"
	} else {
		path += "?count=500"
	}

	var entities []*Entity
	atEnd := false

	for !atEnd {
		batch, err := GetList(client, path)
		if err != nil {
			return nil, err
		}
		entities = append(entities, batch.Data...)
		atEnd = batch.Total < 500
	}

	return entities, nil
}
