package http

import (
	"context"
	"fmt"
	"time"
)

func ExampleUsage() {
	// 创建HTTP客户端
	client := NewClient(&Config{
		Endpoint: "https://api.example.com",
		Timeout:  30 * time.Second,
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Authorization": "Bearer your-token",
		},
	})
	
	ctx := context.Background()
	
	// GET请求
	resp, err := client.Get(ctx, "/api/users")
	if err != nil {
		fmt.Printf("GET请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Printf("GET响应状态码: %d\n", resp.StatusCode)
	
	// GET JSON请求
	var users []map[string]interface{}
	err = client.GetJSON(ctx, "/api/users", &users)
	if err != nil {
		fmt.Printf("GET JSON请求失败: %v\n", err)
		return
	}
	fmt.Printf("获取到 %d 个用户\n", len(users))
	
	// POST请求
	userData := map[string]string{
		"name":  "张三",
		"email": "zhangsan@example.com",
	}
	
	var result map[string]interface{}
	err = client.PostJSON(ctx, "/api/users", userData, &result)
	if err != nil {
		fmt.Printf("POST JSON请求失败: %v\n", err)
		return
	}
	fmt.Printf("创建用户结果: %v\n", result)
	
	// PUT请求
	updateData := map[string]string{
		"name": "李四",
	}
	
	resp, err = client.Put(ctx, "/api/users/123", updateData)
	if err != nil {
		fmt.Printf("PUT请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Printf("PUT响应状态码: %d\n", resp.StatusCode)
	
	// DELETE请求
	resp, err = client.Delete(ctx, "/api/users/123")
	if err != nil {
		fmt.Printf("DELETE请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Printf("DELETE响应状态码: %d\n", resp.StatusCode)
	
	// 动态设置请求头
	client.SetHeader("X-Custom-Header", "custom-value")
	
	// 批量设置请求头
	client.SetHeaders(map[string]string{
		"X-API-Version": "v1",
		"X-Client-ID":   "my-app",
	})
}

