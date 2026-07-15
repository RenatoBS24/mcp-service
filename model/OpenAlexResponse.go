package model

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
)

type OpenAlexResponse struct {
	Results []struct {
		Title    string `json:"title"`
		Doi      string `json:"doi"`
		Abstract string `json:"abstract"`
	} `json:"results"`
}

func SearchOpenAlex(tema string) (string, error) {
	urlApi := fmt.Sprintf("https://api.openalex.org/works?search=%s&per-page=3", url.QueryEscape(tema))
	resp, err := http.Get(urlApi)
	if err != nil {
		return "", err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	body, _ := ioutil.ReadAll(resp.Body)
	var result OpenAlexResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return "", err
	}
	textResponse := "Resultados de OpenAlex:\n\n"
	for i, paper := range result.Results {
		textResponse += fmt.Sprintf("--- Paper %d ---\n", i+1)
		textResponse += fmt.Sprintf("Título: %s\n", paper.Title)
		textResponse += fmt.Sprintf("DOI: %s\n", paper.Doi)
		textResponse += "Abstract o Datos: [Aquí la IA evaluará el texto]\n\n"
	}
	return textResponse, nil
}
