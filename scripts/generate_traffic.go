package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	baseURL = "http://localhost:8080"
	sid     = "1"

	totalUsers = 100 // 模拟 100 个独立用户
	viewRate   = 0.7 // 70% 只访问
	submitRate = 0.2 // 20% 提交
	eduRate    = 0.1 // 10% 只看教育页
)

func main() {
	rand.Seed(time.Now().UnixNano())

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	fmt.Println("Generating synthetic traffic...")
	fmt.Println("Users:", totalUsers)

	for i := 1; i <= totalUsers; i++ {
		ua := fmt.Sprintf("SyntheticUser/%d", i)
		r := rand.Float64()

		switch {
		case r < viewRate:
			visit(client, ua)

		case r < viewRate+submitRate:
			submit(client, ua)

		case r < viewRate+submitRate+eduRate:
			education(client, ua)
		}

		// 模拟真实用户访问间隔
		time.Sleep(time.Duration(rand.Intn(80)+20) * time.Millisecond)
	}

	fmt.Println("Done.")
}

func visit(c *http.Client, ua string) {
	req, _ := http.NewRequest("GET", baseURL+"/ph/s/"+sid, nil)
	req.Header.Set("User-Agent", ua)
	_, _ = c.Do(req)
}

func submit(c *http.Client, ua string) {
	form := url.Values{}
	form.Set("user", "testuser")
	form.Set("pass", "testpass")

	req, _ := http.NewRequest(
		"POST",
		baseURL+"/ph/s/"+sid,
		strings.NewReader(form.Encode()),
	)
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	_, _ = c.Do(req)
}

func education(c *http.Client, ua string) {
	req, _ := http.NewRequest(
		"GET",
		baseURL+"/training/awareness?sid="+sid,
		nil,
	)
	req.Header.Set("User-Agent", ua)
	_, _ = c.Do(req)
}
