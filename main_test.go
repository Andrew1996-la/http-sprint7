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
	city := "moscow"

	tableTest := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(len(cafeList[city]), 100)},
	}

	for _, tt := range tableTest {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			"GET",
			fmt.Sprintf("/cafe?count=%d&city=%s", tt.count, city),
			nil,
		)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())
		if body == "" {
			assert.Equal(t, tt.want, 0)
			continue
		}

		actualCafeCount := len(strings.Split(body, ","))
		assert.Equal(t, tt.want, actualCafeCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tt := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			"GET",
			fmt.Sprintf("/cafe?search=%s&city=%s", tt.search, city),
			nil,
		)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())
		if body == "" {
			assert.Equal(t, tt.wantCount, 0)
			continue
		}

		cafes := strings.Split(body, ",")

		assert.Equal(t, tt.wantCount, len(cafes))

		for _, cafe := range cafes {
			assert.True(
				t,
				strings.Contains(
					strings.ToLower(cafe),
					strings.ToLower(tt.search),
				),
			)
		}
	}
}
