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

// Player 表示玩家信息
type Player struct {
	Address    string    `json:"address"`
	Score      int       `json:"score"`
	Name       string    `json:"name"`
	LastActive time.Time `json:"last_active"`
}

// GameScore 表示游戏得分
type GameScore struct {
	PlayerAddress string    `json:"player_address"`
	GameType      string    `json:"game_type"`
	Score         int       `json:"score"`
	Timestamp     time.Time `json:"timestamp"`
}

// LeaderboardEntry 表示排行榜条目
type LeaderboardEntry struct {
	Rank    int    `json:"rank"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Score   int    `json:"score"`
}

// GameState 表示游戏状态
type GameState struct {
	Players map[string]*Player `json:"players"`
	Scores  []GameScore        `json:"scores"`
}

var (
	gameState = GameState{
		Players: make(map[string]*Player),
		Scores:  make([]GameScore, 0),
	}
	dataFile = "game_data.json"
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
	http.HandleFunc("/api/set-username", setUsername)
	http.HandleFunc("/api/submit-score", submitScore)
	http.HandleFunc("/api/leaderboard", getLeaderboard)

	fmt.Printf("🚀 区块链主题游戏服务器启动成功!\n")
	fmt.Printf("🎮 区块链挖矿游戏已启用\n")
	fmt.Printf("🏆 持久化排行榜系统已启用\n")
	fmt.Printf("💾 数据持久化已启用\n")
	fmt.Printf("🌐 访问地址: http://localhost:%s\n", port)
	fmt.Printf("📌 请确保防火墙允许相应端口访问\n")

	// 启动服务器
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, nil))
}

// serveIndex 提供主页
func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "creative-hot-game.html")
}

// loadData 从文件加载数据
func loadData() {
	file, err := ioutil.ReadFile(dataFile)
	if err != nil {
		fmt.Printf("未找到数据文件，将创建新的数据文件: %v\n", err)
		return
	}

	err = json.Unmarshal(file, &gameState)
	if err != nil {
		fmt.Printf("解析数据文件失败: %v\n", err)
		gameState = GameState{
			Players: make(map[string]*Player),
			Scores:  make([]GameScore, 0),
		}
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
	}
}

// setUsername 设置用户名
func setUsername(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name string `json:"name"`
		Address string `json:"address"`
	}
	
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// 如果没有提供地址，则生成一个模拟地址
	if req.Address == "" {
		req.Address = generateMockAddress()
	}

	// 创建或更新玩家信息
	player := &Player{
		Address:    req.Address,
		Name:       req.Name,
		Score:      0,
		LastActive: time.Now(),
	}
	gameState.Players[req.Address] = player

	saveData() // 保存数据

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Username set successfully",
		"player":  player,
	})
}

// submitScore 提交游戏得分
func submitScore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PlayerAddress string `json:"player_address"`
		GameType      string `json:"game_type"`
		Score         int    `json:"score"`
	}
	
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// 检查玩家是否存在
	player, exists := gameState.Players[req.PlayerAddress]
	if !exists {
		// 如果玩家不存在，创建一个新玩家
		player = &Player{
			Address:    req.PlayerAddress,
			Name:       "匿名玩家",
			Score:      0,
			LastActive: time.Now(),
		}
		gameState.Players[req.PlayerAddress] = player
	}

	// 更新玩家总分
	player.Score += req.Score
	player.LastActive = time.Now()

	// 记录得分
	score := GameScore{
		PlayerAddress: req.PlayerAddress,
		GameType:      req.GameType,
		Score:         req.Score,
		Timestamp:     time.Now(),
	}
	gameState.Scores = append(gameState.Scores, score)

	saveData() // 保存数据

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"message":  "Score submitted successfully",
		"new_score": player.Score,
	})
}

// getLeaderboard 获取排行榜
func getLeaderboard(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	// 创建临时切片进行排序
	tempPlayers := make([]*Player, 0, len(gameState.Players))
	for _, player := range gameState.Players {
		tempPlayers = append(tempPlayers, player)
	}

	// 按分数降序排序
	for i := 0; i < len(tempPlayers)-1; i++ {
		for j := i + 1; j < len(tempPlayers); j++ {
			if tempPlayers[i].Score < tempPlayers[j].Score {
				tempPlayers[i], tempPlayers[j] = tempPlayers[j], tempPlayers[i]
			}
		}
	}

	// 生成排行榜条目
	entries := make([]LeaderboardEntry, 0)
	for i, player := range tempPlayers {
		entry := LeaderboardEntry{
			Rank:    i + 1,
			Name:    player.Name,
			Address: maskAddress(player.Address),
			Score:   player.Score,
		}
		entries = append(entries, entry)
		
		// 只返回前20名
		if len(entries) >= 20 {
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"entries":     entries,
		"total_players": len(gameState.Players),
	})
}

// generateMockAddress 生成模拟地址
func generateMockAddress() string {
	return fmt.Sprintf("0x%s", randomString(40))
}

// randomString 生成随机字符串
func randomString(length int) string {
	charset := "abcdef0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}

// maskAddress 将地址中间部分替换为省略号
func maskAddress(address string) string {
	if len(address) < 10 {
		return address
	}
	return address[:6] + "..." + address[len(address)-4:]
}