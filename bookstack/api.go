package bookstack

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Api struct {
	baseUrl     string
	tokenId     string
	tokenSecret string
	httpClient  *http.Client
}

func NewApi(baseUrl string, tokenId string, tokenSecret string) *Api {
	return &Api{
		baseUrl:     baseUrl,
		tokenId:     tokenId,
		tokenSecret: tokenSecret,
		httpClient:  &http.Client{},
	}
}

func createGetRequest(api *Api, path string) (*http.Request, error) {
	fullPath := strings.TrimRight(api.baseUrl, "/") + "/api/" + strings.TrimLeft(path, "/")
	req, err := http.NewRequest("GET", fullPath, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Token %s:%s", api.tokenId, api.tokenSecret))
	return req, nil
}

func Get(api *Api, path string) (io.Reader, error) {
	req, err := createGetRequest(api, path)
	if err != nil {
		return nil, err
	}

	resp, err := api.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("recieved non-success status code %d", resp.StatusCode)
	}

	return resp.Body, nil
}

func GetJson[T any](api *Api, path string, result *T) error {
	reader, err := Get(api, path)
	if err != nil {
		return err
	}

	decoder := json.NewDecoder(reader)
	err = decoder.Decode(result)

	return err
}

func GetList(api *Api, path string) (*ListResponse, error) {
	req, err := createGetRequest(api, path)
	if err != nil {
		return nil, err
	}

	resp, err := api.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("recieved non-success status code %d", resp.StatusCode)
	}

	var data = &ListResponse{}
	err = GetJson(api, path, data)
	return data, err
}

func GetListRecursive(api *Api, path string) ([]*Entity, error) {
	if strings.Contains(path, "?") {
		path += "&count=500"
	} else {
		path += "?count=500"
	}

	var models []*Entity
	atEnd := false

	for !atEnd {
		resp, err := GetList(api, path)
		if err != nil {
			return nil, err
		}
		models = append(models, resp.Data...)
		atEnd = resp.Total < 500
	}

	return models, nil
}
