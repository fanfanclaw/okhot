package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// CoinPriceResponse 表示API响应结构
type CoinPriceResponse struct {
	Ticker struct {
		Base  string `json:"base"`
		Target string `json:"target"`
		Price string `json:"price"`
	} `json:"ticker"`
	Timestamp int64 `json:"timestamp"`
}

func getBTCPrice() error {
	// 使用CoinAPI获取BTC价格
	url := "https://api.binance.com/api/v3/ticker/price?symbol=BTCUSDT"
	
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %v", err)
	}
	
	var result struct {
		Symbol string `json:"symbol"`
		Price  string `json:"price"`
	}
	
	err = json.Unmarshal(body, &result)
	if err != nil {
		return fmt.Errorf("解析JSON失败: %v", err)
	}
	
	currentTime := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("📅 时间: %s\n", currentTime)
	fmt.Printf("🪙 BTC价格: $%s\n", result.Price)
	
	// 计算价格变化（这里简单对比上次价格，实际需要数据库或文件存储历史数据）
	return nil
}

func main() {
	fmt.Println("💰 查询BTC价格")
	fmt.Println("==================")
	
	err := getBTCPrice()
	if err != nil {
		fmt.Printf("❌ 错误: %v\n", err)
		return
	}
	
	fmt.Println("==================")
	fmt.Println("✅ 查询完成")
}