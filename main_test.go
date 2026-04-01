package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	pattern := "/cafe?city=moscow&count=%d"
	countsToCheck := []int{0, 1, 2, 100}

	for _, countParameter := range countsToCheck {
		v := fmt.Sprintf(pattern, countParameter)
		expectedCount := min(countParameter, len(cafeList["moscow"]))

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		bodyValue := response.Body.String()
		actualCount := 0
		if len(bodyValue) != 0 {
			actualCount = len(strings.Split(bodyValue, ","))
		}

		assert.Equal(t, expectedCount, actualCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	pattern := "/cafe?city=moscow&search=%s"

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, requestData := range requests {
		v := fmt.Sprintf(pattern, requestData.search)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		bodyValue := strings.ToLower(response.Body.String())
		foundCafes := []string{}
		if len(bodyValue) != 0 {
			foundCafes = strings.Split(bodyValue, ",")
		}

		assert.Equal(t, len(foundCafes), requestData.wantCount)
		for _, cafe := range foundCafes {
			assert.True(t, strings.Contains(cafe, requestData.search))
		}
	}
}
