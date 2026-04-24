package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	config := &Config{
		Endpoint: "http://localhost:8080",
		Timeout:  10 * time.Second,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}
	
	client := NewClient(config)
	
	if client.Endpoint != "http://localhost:8080" {
		t.Errorf("期望端点 %s，实际得到 %s", "http://localhost:8080", client.Endpoint)
	}
	
	if client.Timeout != 10*time.Second {
		t.Errorf("期望超时时间 %v，实际得到 %v", 10*time.Second, client.Timeout)
	}
	
	if client.headers["Content-Type"] != "application/json" {
		t.Errorf("期望Content-Type %s，实际得到 %s", "application/json", client.headers["Content-Type"])
	}
}

func TestNewClientWithNilConfig(t *testing.T) {
	client := NewClient(nil)
	
	if client.Endpoint != "" {
		t.Errorf("期望端点为空，实际得到 %s", client.Endpoint)
	}
	
	if client.Timeout != 30*time.Second {
		t.Errorf("期望默认超时时间 %v，实际得到 %v", 30*time.Second, client.Timeout)
	}
}

func TestBuildURL(t *testing.T) {
	client := &Client{
		Endpoint: "http://localhost:8080",
	}
	
	url := client.buildURL("/api/test")
	expected := "http://localhost:8080/api/test"
	if url != expected {
		t.Errorf("期望URL %s，实际得到 %s", expected, url)
	}
	
	client.Endpoint = ""
	url = client.buildURL("/api/test")
	expected = "/api/test"
	if url != expected {
		t.Errorf("期望URL %s，实际得到 %s", expected, url)
	}
}

func TestGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("期望方法 %s，实际得到 %s", http.MethodGet, r.Method)
		}
		if r.URL.Path != "/api/test" {
			t.Errorf("期望路径 %s，实际得到 %s", "/api/test", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test response"))
	}))
	defer server.Close()
	
	client := NewClient(&Config{
		Endpoint: server.URL,
		Timeout:  5 * time.Second,
	})
	
	ctx := context.Background()
	resp, err := client.Get(ctx, "/api/test")
	if err != nil {
		t.Fatalf("GET请求失败: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		t.Errorf("期望状态码 %d，实际得到 %d", http.StatusOK, resp.StatusCode)
	}
}

func TestPost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("期望方法 %s，实际得到 %s", http.MethodPost, r.Method)
		}
		if r.URL.Path != "/api/test" {
			t.Errorf("期望路径 %s，实际得到 %s", "/api/test", r.URL.Path)
		}
		
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("解析请求体失败: %v", err)
		}
		
		if body["message"] != "test" {
			t.Errorf("期望消息 %s，实际得到 %s", "test", body["message"])
		}
		
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"status": "success"}`))
	}))
	defer server.Close()
	
	client := NewClient(&Config{
		Endpoint: server.URL,
		Timeout:  5 * time.Second,
	})
	
	ctx := context.Background()
	requestBody := map[string]string{"message": "test"}
	resp, err := client.Post(ctx, "/api/test", requestBody)
	if err != nil {
		t.Fatalf("POST请求失败: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("期望状态码 %d，实际得到 %d", http.StatusCreated, resp.StatusCode)
	}
}

func TestGetJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"name": "test", "value": 123}`))
	}))
	defer server.Close()
	
	client := NewClient(&Config{
		Endpoint: server.URL,
		Timeout:  5 * time.Second,
	})
	
	ctx := context.Background()
	var result map[string]interface{}
	err := client.GetJSON(ctx, "/api/test", &result)
	if err != nil {
		t.Fatalf("GetJSON失败: %v", err)
	}
	
	if result["name"] != "test" {
		t.Errorf("期望name %s，实际得到 %s", "test", result["name"])
	}
	
	if result["value"] != float64(123) {
		t.Errorf("期望value %v，实际得到 %v", 123, result["value"])
	}
}

func TestPostJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"status": "success", "id": 456}`))
	}))
	defer server.Close()
	
	client := NewClient(&Config{
		Endpoint: server.URL,
		Timeout:  5 * time.Second,
	})
	
	ctx := context.Background()
	requestBody := map[string]string{"message": "test"}
	var result map[string]interface{}
	err := client.PostJSON(ctx, "/api/test", requestBody, &result)
	if err != nil {
		t.Fatalf("PostJSON失败: %v", err)
	}
	
	if result["status"] != "success" {
		t.Errorf("期望status %s，实际得到 %s", "success", result["status"])
	}
	
	if result["id"] != float64(456) {
		t.Errorf("期望id %v，实际得到 %v", 456, result["id"])
	}
}

func TestSetHeader(t *testing.T) {
	client := NewClient(nil)
	client.SetHeader("Authorization", "Bearer token123")
	
	if client.headers["Authorization"] != "Bearer token123" {
		t.Errorf("期望Authorization头 %s，实际得到 %s", "Bearer token123", client.headers["Authorization"])
	}
}

func TestSetHeaders(t *testing.T) {
	client := NewClient(nil)
	headers := map[string]string{
		"Authorization": "Bearer token123",
		"Content-Type":  "application/json",
	}
	client.SetHeaders(headers)
	
	if client.headers["Authorization"] != "Bearer token123" {
		t.Errorf("期望Authorization头 %s，实际得到 %s", "Bearer token123", client.headers["Authorization"])
	}
	
	if client.headers["Content-Type"] != "application/json" {
		t.Errorf("期望Content-Type头 %s，实际得到 %s", "application/json", client.headers["Content-Type"])
	}
}

