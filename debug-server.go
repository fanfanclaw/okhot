package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// Flame 表示一个火焰（用户）
type Flame struct {
	ID      string    `json:"id"`
	Twitter string    `json:"twitter"`
	CA      string    `json:"ca"`
	X       float64   `json:"x"`
	Y       float64   `json:"y"`
	Clicks  int       `json:"clicks"`
	Created time.Time `json:"created"`
}

// GameState 游戏状态
type GameState struct {
	Flames     []Flame            `json:"flames"`
	ClickStats map[string]int     `json:"click_stats"`
}

var (
	gameState = GameState{
		Flames:     make([]Flame, 0),
		ClickStats: make(map[string]int),
	}
	dataFile = "fire_game_data.json"
	mu       sync.Mutex
)

func main() {
	port := "8080"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	// 加载现有数据
	loadData()

	// 设置路由
	http.HandleFunc("/", serveIndex)
	http.HandleFunc("/api/save-flame", saveFlame)
	http.HandleFunc("/api/get-flames", getFlames)
	http.HandleFunc("/api/get-leaderboard", getLeaderboard)

	fmt.Printf("服务器启动在端口 %s\n", port)

	// 启动服务器
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, nil))
}

// serveIndex 提供主页
func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "fire-game.html")
}

// loadData 从文件加载数据
func loadData() {
	file, err := ioutil.ReadFile(dataFile)
	if err != nil {
		fmt.Printf("未找到数据文件: %v\n", err)
		// 创建一个空的数据文件
		initialData := GameState{
			Flames:     make([]Flame, 0),
			ClickStats: make(map[string]int),
		}
		saveGameState(initialData)
		return
	}

	err = json.Unmarshal(file, &gameState)
	if err != nil {
		fmt.Printf("解析数据文件失败: %v\n", err)
		gameState = GameState{
			Flames:     make([]Flame, 0),
			ClickStats: make(map[string]int),
		}
	}
	fmt.Printf("加载了 %d 个火焰和 %d 个点击统计\n", len(gameState.Flames), len(gameState.ClickStats))
}

// saveGameState 保存游戏状态到文件
func saveGameState(state GameState) {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		fmt.Printf("序列化数据失败: %v\n", err)
		return
	}

	err = ioutil.WriteFile(dataFile, data, 0644)
	if err != nil {
		fmt.Printf("写入数据文件失败: %v\n", err)
		return
	}
}

// saveData 保存数据到文件
func saveData() {
	mu.Lock()
	defer mu.Unlock()

	data, err := json.MarshalIndent(gameState, "", "  ")
	if err != nil {
		fmt.Printf("序列化数据失败: %v\n", err)
		return
	}

	err = ioutil.WriteFile(dataFile, data, 0644)
	if err != nil {
		fmt.Printf("写入数据文件失败: %v\n", err)
		return
	}
	fmt.Printf("数据已保存: %d 个火焰, %d 个点击统计\n", len(gameState.Flames), len(gameState.ClickStats))
}

// saveFlame 保存火焰
func saveFlame(w http.ResponseWriter, r *http.Request) {
	fmt.Println("收到保存火焰请求")
	
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		fmt.Printf("读取请求体失败: %v\n", err)
		http.Error(w, "Cannot read request body", http.StatusBadRequest)
		return
	}
	fmt.Printf("请求体: %s\n", string(body))

	var req struct {
		Twitter string  `json:"twitter"`
		CA      string  `json:"ca"`
		X       float64 `json:"x"`
		Y       float64 `json:"y"`
	}
	
	err = json.Unmarshal(body, &req)
	if err != nil {
		fmt.Printf("解码请求失败: %v\n", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// 检查是否已存在
	for _, flame := range gameState.Flames {
		if flame.Twitter == req.Twitter {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"message": "Twitter user already exists",
			})
			fmt.Printf("Twitter用户已存在: %s\n", req.Twitter)
			return
		}
		if flame.CA == req.CA {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"message": "CA address already exists",
			})
			fmt.Printf("CA地址已存在: %s\n", req.CA)
			return
		}
	}

	// 创建新火焰
	flame := Flame{
		ID:      fmt.Sprintf("flame_%d_%s", time.Now().Unix(), req.Twitter),
		Twitter: req.Twitter,
		CA:      req.CA,
		X:       req.X,
		Y:       req.Y,
		Clicks:  0,
		Created: time.Now(),
	}

	gameState.Flames = append(gameState.Flames, flame)
	
	// 初始化点击统计
	if _, exists := gameState.ClickStats[req.Twitter]; !exists {
		gameState.ClickStats[req.Twitter] = 0
	}

	fmt.Printf("准备保存数据...\n")
	saveData() // 保存数据
	fmt.Printf("数据已保存，准备返回响应\n")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Flame saved successfully",
		"flame":   flame,
	})
	
	fmt.Printf("火焰已保存: %s\n", req.Twitter)
}

// getFlames 获取所有火焰
func getFlames(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	fmt.Printf("返回火焰列表: %d 个火焰\n", len(gameState.Flames))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"flames":  gameState.Flames,
	})
}

// LeaderboardEntry 排行榜条目
type LeaderboardEntry struct {
	Name   string `json:"name"`
	CA     string `json:"ca"`
	Clicks int    `json:"clicks"`
}

// getLeaderboard 获取排行榜
func getLeaderboard(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	fmt.Printf("返回排行榜: %d 个点击统计\n", len(gameState.ClickStats))

	// 创建排行榜条目
	entries := make([]LeaderboardEntry, 0, len(gameState.ClickStats))
	for twitter, clicks := range gameState.ClickStats {
		// 找到对应的CA地址
		caAddr := ""
		for _, flame := range gameState.Flames {
			if flame.Twitter == twitter {
				caAddr = flame.CA
				break
			}
		}
		
		entries = append(entries, LeaderboardEntry{
			Name:   twitter,
			CA:     caAddr,
			Clicks: clicks,
		})
	}

	// 简单的冒泡排序
	n := len(entries)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if entries[j].Clicks < entries[j+1].Clicks {
				entries[j], entries[j+1] = entries[j+1], entries[j]
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"leaderboard": entries,
	})
}