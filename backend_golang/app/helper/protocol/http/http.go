package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	client *http.Client

	Endpoint string
	Timeout  time.Duration
	headers  map[string]string
}

type Config struct {
	Endpoint string
	Timeout  time.Duration
	Headers  map[string]string
}

func NewClient(config *Config) *Client {
	if config == nil {
		config = &Config{}
	}

	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	return &Client{
		client: &http.Client{
			Timeout: config.Timeout,
		},
		Endpoint: config.Endpoint,
		headers:  config.Headers,
		Timeout:  config.Timeout,
	}
}

func (r *Client) buildURL(path string) string {
	if r.Endpoint == "" {
		return path
	}
	return fmt.Sprintf("%s%s", r.Endpoint, path)
}
func (r *Client) buildRequest(ctx context.Context, method, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	for key, value := range r.headers {
		req.Header.Set(key, value)
	}

	return req, nil
}
func (r *Client) buildBodyReader(body interface{}) io.Reader {
	var bodyReader io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil
		}
		bodyReader = bytes.NewBuffer(jsonData)
	}
	return bodyReader
}
func (r *Client) doRequest(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	url := r.buildURL(path)
	req, err := r.buildRequest(ctx, method, url, body)
	if err != nil {
		return nil, err
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("执行请求失败: %w", err)
	}

	return resp, nil
}

func (r *Client) Get(ctx context.Context, path string) (*http.Response, error) {
	return r.doRequest(ctx, http.MethodGet, path, nil)
}
func (r *Client) Post(ctx context.Context, path string, body interface{}) (*http.Response, error) {
	return r.doRequest(ctx, http.MethodPost, path, r.buildBodyReader(body))
}
func (r *Client) Put(ctx context.Context, path string, body interface{}) (*http.Response, error) {
	return r.doRequest(ctx, http.MethodPut, path, r.buildBodyReader(body))
}
func (r *Client) Delete(ctx context.Context, path string) (*http.Response, error) {
	return r.doRequest(ctx, http.MethodDelete, path, nil)
}

func (r *Client) PostWithContentType(ctx context.Context, path string, body io.Reader, contentType string) (*http.Response, error) {
	url := r.buildURL(path)
	req, err := r.buildRequest(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", contentType)

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("执行POST请求失败: %w", err)
	}

	return resp, nil
}

func (r *Client) SetHeader(key, value string) {
	if r.headers == nil {
		r.headers = make(map[string]string)
	}

	r.headers[key] = value
}
func (r *Client) SetHeaders(headers map[string]string) {
	if r.headers == nil {
		r.headers = make(map[string]string)
	}

	for key, value := range headers {
		r.headers[key] = value
	}
}

func (r *Client) GetJSON(ctx context.Context, path string, result interface{}) error {
	resp, err := r.Get(ctx, path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP请求失败，状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应体失败: %w", err)
	}

	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("解析JSON响应失败: %w", err)
	}

	return nil
}
func (r *Client) PostJSON(ctx context.Context, path string, body interface{}, result interface{}) error {
	resp, err := r.Post(ctx, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("HTTP请求失败，状态码: %d", resp.StatusCode)
	}

	if result != nil {
		responseBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("读取响应体失败: %w", err)
		}

		if err := json.Unmarshal(responseBody, result); err != nil {
			return fmt.Errorf("解析JSON响应失败: %w", err)
		}
	}

	return nil
}

