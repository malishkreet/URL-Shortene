package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"url-Shortener/internal/service"
	"url-Shortener/internal/storage/memory"
)

func newTestHandler() *ShortenerHandler {
	store := memory.NewMemoryStorage()

	gen := func() (string, error) {
		return "AAAAAAAAAA", nil
	}

	service := service.NewServiceGenerator(store, gen)
	return NewHandler(service)
}

func decode(testing *testing.T, resRec *httptest.ResponseRecorder) map[string]string {
	testing.Helper()
	var res map[string]string
	if err := json.NewDecoder(resRec.Body).Decode(&res); err != nil {
		testing.Fatal("couldn't parse JSON:", err)
	}
	return res
}

func TestPOST_CreateShortURL_OK_Return(testing *testing.T) {
	handlerS := newTestHandler()

	body := `{"url":"https://a.com/"}`
	req := httptest.NewRequest(http.MethodPost, "http://localhost/shorten", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handlerS.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		testing.Fatal("expected 200, received:", rr.Code, "body:", rr.Body.String())
	}

	res := decode(testing, rr)
	if res["short_url"] != "AAAAAAAAAA" {
		testing.Fatal("incorrect short_url:", res["short_url"])
	}
}

func TestPOST_CreateShortURL_InvalidJSON(testing *testing.T) {
	handlerS := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "http://localhost/shorten", bytes.NewBufferString(`{bad`))
	rr := httptest.NewRecorder()

	handlerS.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		testing.Fatal("expected 400, received:", rr.Code, "body:", rr.Body.String())
	}

	res := decode(testing, rr)
	if res["error"] != "invalid json" {
		testing.Fatal("incorrect error:", res["error"])
	}
}

func TestPOST_CreateShortURL_InvalidURL(testing *testing.T) {
	handlerS := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "http://localhost/shorten", bytes.NewBufferString(`{"url":"a"}`))
	rr := httptest.NewRecorder()

	handlerS.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		testing.Fatal("expected 400, received:", rr.Code, "body:", rr.Body.String())
	}

	res := decode(testing, rr)
	if res["error"] != "invalid url" {
		testing.Fatal("incorrect error:", res["error"])
	}
}

func TestGET_GetOriginalURL_OK(testing *testing.T) {
	handlerS := newTestHandler()

	post := httptest.NewRequest(http.MethodPost, "http://localhost/shorten",
		bytes.NewBufferString(`{"url":"https://a.com"}`),
	)
	postRR := httptest.NewRecorder()
	handlerS.ServeHTTP(postRR, post)
	if postRR.Code != http.StatusOK {
		testing.Fatal("shorten: expected 200, received:", postRR.Code, "body:", postRR.Body.String())
	}

	get := httptest.NewRequest(http.MethodGet, "http://localhost/AAAAAAAAAA", nil)
	getRR := httptest.NewRecorder()
	handlerS.ServeHTTP(getRR, get)

	if getRR.Code != http.StatusOK {
		testing.Fatal("resolve: expected 200, received:", getRR.Code, "body:", getRR.Body.String())
	}

	res := decode(testing, getRR)
	if res["original_url"] != "https://a.com" {
		testing.Fatal("incorrect error:", res["error"])
	}
}

func TestGET_GetOriginalURL_NotFound(testing *testing.T) {
	handlerS := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "http://localhost/NOPE", nil)
	rr := httptest.NewRecorder()

	handlerS.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		testing.Fatal("expected 404, received:", rr.Code, "body:", rr.Body.String())
	}

	res := decode(testing, rr)
	if res["error"] != "not found" {
		testing.Fatal("incorrect error:", res["error"])
	}
}

func TestGET_BadPath_WithSlash_NotFound(testing *testing.T) {
	handlerS := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "http://localhost/a/b", nil)
	rr := httptest.NewRecorder()

	handlerS.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		testing.Fatal("expected 404, received:", rr.Code, "body:", rr.Body.String())
	}
}

func TestGET_BadPath_Empty_NotFound(testing *testing.T) {
	handlerS := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "http://localhost/", nil)
	rr := httptest.NewRecorder()

	handlerS.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		testing.Fatal("expected 404, received:", rr.Code, "body:", rr.Body.String())
	}
}

func TestOtherMethod_NotFound(testing *testing.T) {
	handlerS := newTestHandler()

	req := httptest.NewRequest(http.MethodPut, "http://localhost/shorten", nil)
	rr := httptest.NewRecorder()

	handlerS.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		testing.Fatal("expected 404, received:", rr.Code, "body:", rr.Body.String())
	}
}