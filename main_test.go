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
		Target        string
		ExpectedError string
		ExpectedCode  int
	}{
		{"/cafe", "unknown city", http.StatusBadRequest},
		{"/cafe?city=omsk", "unknown city", http.StatusBadRequest},
		{"/cafe?city=tula&count=na", "incorrect count", http.StatusBadRequest},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.Target, nil)
		handler.ServeHTTP(response, req)

		body := response.Body.String()
		body = strings.TrimSpace(body)

		assert.Equal(t, v.ExpectedCode, response.Code)
		assert.Equal(t, v.ExpectedError, body)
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

		require.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(100, len(cafeList["moscow"]))},
	}

	for _, v := range requests {
		responce := httptest.NewRecorder()
		request := httptest.NewRequest("GET", fmt.Sprintf("/cafe?count=%d&city=moscow", v.count), nil)
		handler.ServeHTTP(responce, request)

		require.Equal(t, http.StatusOK, responce.Code)

		line := strings.TrimSpace(responce.Body.String())
		if line == "" {
			assert.Equal(t, v.want, 0)
			continue
		}
		actual := strings.Split(line, ",")

		assert.Equal(t, v.want, len(actual))
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
		{"сытый", 1},
	}

	for _, v := range requests {
		responce := httptest.NewRecorder()
		request := httptest.NewRequest("GET", fmt.Sprintf("/cafe?search=%s&city=moscow", v.search), nil)
		handler.ServeHTTP(responce, request)

		require.Equal(t, http.StatusOK, responce.Code)

		line := strings.TrimSpace(responce.Body.String())
		list := strings.Split(line, ",")

		count := 0
		for _, j := range list {
			if strings.Contains(strings.ToLower(j), strings.ToLower(v.search)) {
				count++
			}
		}

		assert.Equal(t, v.wantCount, count)
	}
}
