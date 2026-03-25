package handlers

import (
	"app/internal/models"
	"app/internal/repositories"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SearchHandler(c *gin.Context) {
	var searchRequest models.SearchResult
	if err := c.ShouldBindQuery(&searchRequest); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Status:  "error",
			Message: "Invalid query parameters: " + err.Error(),
		})
		return
	}
	println(searchRequest.Word)
	data := interface{}(nil)
	resp, err := repositories.SearchDocuments("pages", searchRequest.Word, searchRequest.Limit*(searchRequest.Page-1), searchRequest.Limit)
	if err != nil {
		c.JSON(400, models.Response{
			Status:  "error",
			Message: err.Error(),
		})
	}
	defer resp.Body.Close()
	if resp.IsError() {
		c.JSON(400, models.Response{
			Status:  "error",
			Message: "Error in search query",
		})
		return
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		c.JSON(400, models.Response{
			Status:  "error",
			Message: "Error decoding search results",
		})
		return
	}
	c.JSON(http.StatusOK, models.Response{
		Status:  "success",
		Data:    data,
		Message: "successfully fetched data",
	})
}
