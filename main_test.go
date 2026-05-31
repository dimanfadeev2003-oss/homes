package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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

	request := []struct {
		url  string
		want int
	}{
		{"/cafe?count=0&city=moscow", 0},
		{"/cafe?count=1&city=moscow", 1},
		{"/cafe?count=2&city=moscow", 2},
		{"/cafe?count=100&city=moscow", len(cafeList["moscow"])},
	}

	for _, q := range request {
		res := httptest.NewRecorder()
		req := httptest.NewRequest("GET", q.url, nil)
		handler.ServeHTTP(res, req)
		split := strings.Split(strings.TrimSpace(res.Body.String()), ",")

		if len(split) == 1 && split[0] == "" {
			split = split[:len(split)-1]
		}

		assert.Equal(t, http.StatusOK, res.Code)
		assert.Equal(t, q.want, len(split))
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	request := []struct {
		url  string
		want int
		str  string
	}{
		{"/cafe?search=фасоль&city=moscow", 0, ""},
		{"/cafe?search=кофе&city=moscow", 2, "кофе"},
		{"/cafe?search=вилка&city=moscow", 1, "вилка"},
	}

	for _, q := range request {
		res := httptest.NewRecorder()
		req := httptest.NewRequest("GET", q.url, nil)
		handler.ServeHTTP(res, req)

		var cafe []string

		if strings.TrimSpace(res.Body.String()) == "" {
			cafe = []string{}
		} else {
			cafe = strings.Split(strings.TrimSpace(res.Body.String()), ",")
		}

		assert.Equal(t, http.StatusOK, res.Code)
		assert.Equal(t, q.want, len(cafe))

		for _, w := range cafe {
			if !strings.Contains(strings.ToLower(w), q.str) {
				t.Errorf("в строке %s не найдена строка %s", w, q.str)
			}
		}
	}
}
