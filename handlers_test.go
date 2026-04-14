package main

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUploadHandler_WrongMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/upload", nil)
	w := httptest.NewRecorder()

	uploadHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
}

func TestUploadHandler_Success(t *testing.T) {
	// Create fake image
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	var imgBuf bytes.Buffer
	png.Encode(&imgBuf, img)

	// Create multipart form
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, _ := writer.CreateFormFile("image", "test.png")
	part.Write(imgBuf.Bytes())

	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()

	uploadHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected ASCII output in response")
	}
}

func TestUploadHandler_InvalidFile(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, _ := writer.CreateFormFile("image", "test.txt")
	part.Write([]byte("not an image"))

	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()

	uploadHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestNotFoundHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/ranom", nil)
	w := httptest.NewRecorder()

	notFoundHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

// Integration test

func TestFullServer(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /upload", uploadHandler)
	mux.HandleFunc("GET /{$}", indexHandler)
	mux.HandleFunc("/", notFoundHandler)

	server := httptest.NewServer(mux)
	defer server.Close()

	// create fake image
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	var imgBuf bytes.Buffer
	png.Encode(&imgBuf, img)

	// create form
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, _ := writer.CreateFormFile("image", "test.png")
	part.Write(imgBuf.Bytes())
	writer.Close()

	req, _ := http.NewRequest("POST", server.URL+"/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}
