package repositories

import (
	"app/internal/config"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

var esClient *elasticsearch.Client

func Init() {
	config := config.Load()
	println(config.ESHost)
	cfg := elasticsearch.Config{
		Addresses: []string{
			config.ESHost,
		},
	}
	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		println("Error creating Elasticsearch client:", err.Error())
		return
	}
	res, err := client.Info()
	if err != nil {
		println("Error getting Elasticsearch info:", err.Error())
		return
	}
	defer res.Body.Close()
	esClient = client
}

func CreateIndex(indexName string) error {
	res, err := esClient.Indices.Create(indexName)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return nil
}

func InsertDocument(indexName string, document interface{}) error {
	modified, err := json.Marshal(document)
	if err != nil {
		return err
	}
	req := esapi.IndexRequest{
		Index:      indexName,
		DocumentID: "",
		Body:       bytes.NewReader(modified),
		Refresh:    "true",
	}
	res, err := req.Do(context.Background(), esClient)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("error inserting document: %s", res.String())
	}
	return nil
}

func SearchDocuments(indexName string, query string, from, size int) (*esapi.Response, error) {
	searchBody := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":     query,
				"fields":    []string{"Title", "Description"},
				"fuzziness": "AUTO", // handles typos
			},
		},
	}
	data, err := json.Marshal(searchBody)
	if err != nil {
		log.Println("Error marshaling search query:", err.Error())
		return nil, err
	}
	res, err := esClient.Search(
		esClient.Search.WithIndex(indexName),
		esClient.Search.WithBody(bytes.NewReader(data)),
		esClient.Search.WithPretty(),
		esClient.Search.WithFilterPath("hits"),
		esClient.Search.WithFrom(from),
		esClient.Search.WithSize(size),
	)
	if err != nil {
		log.Println("Error executing search query:", err.Error())
		return nil, err
	}
	return res, nil
}
