package bookstack

import (
	"fmt"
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

func createGetRequest(api Api, path string) (*http.Request, error) {
	fullPath := strings.TrimRight(api.baseUrl, "/") + "/api/" + strings.TrimLeft(path, "/")
	req, err := http.NewRequest("GET", fullPath, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("%s:%s", api.tokenId, api.tokenSecret))
	return req, nil
}

func GetList[M Model](api Api, path string) (*ListResponse[M], error) {
	req, err := createGetRequest(api, path)
	if err != nil {
		return nil, err
	}

	resp, err := api.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	return &ListResponse[M]{}, nil
}
