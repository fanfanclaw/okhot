package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// Player 结构体表示玩家信息
type Player struct {
	Address string  `json:"address"`
	Score   int     `json:"score"`
	Name    string  `json:"name"`
	LastActive time.Time `json:"last_active"`
}

// GameScore 结构体表示游戏得分
type GameScore struct {
	PlayerAddress string `json:"player_address"`
	GameType      string `json:"game_type"`
	Score         int    `json:"score"`
	Timestamp     time.Time `json:"timestamp"`
}

// LeaderboardEntry 结构体表示排行榜条目
type LeaderboardEntry struct {
	Rank  int    `json:"rank"`
	Name  string `json:"name"`
	Address string `json:"address"`
	Score int    `json:"score"`
}

var (
	players   = make(map[string]*Player)
	scores    = make([]GameScore, 0)
	mu        sync.Mutex
)

func main() {
	port := "8080"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	// 设置路由
	http.HandleFunc("/", serveIndex)
	http.HandleFunc("/api/connect-wallet", connectWallet)
	http.HandleFunc("/api/submit-score", submitScore)
	http.HandleFunc("/api/leaderboard", getLeaderboard)
	http.HandleFunc("/api/player-info", getPlayerInfo)

	fmt.Printf("🚀 增强版Web服务器启动成功!\n")
	fmt.Printf("🎮 游戏功能已启用\n")
	fmt.Printf("🏆 排行榜系统已启用\n")
	fmt.Printf("🌐 访问地址: http://localhost:%s\n", port)
	fmt.Printf("📌 请确保防火墙允许相应端口访问\n")

	// 启动服务器
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, nil))
}

// serveIndex 提供主页
func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index-simple.html")
}

// connectWallet 处理钱包连接
func connectWallet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Address string `json:"address"`
		Name    string `json:"name"`
	}
	
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// 创建或更新玩家信息
	player := &Player{
		Address: req.Address,
		Name:    req.Name,
		Score:   0,
		LastActive: time.Now(),
	}
	players[req.Address] = player

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Wallet connected successfully",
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
	player, exists := players[req.PlayerAddress]
	if !exists {
		http.Error(w, "Player not found", http.StatusNotFound)
		return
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
	scores = append(scores, score)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Score submitted successfully",
		"new_score": player.Score,
	})
}

// getLeaderboard 获取排行榜
func getLeaderboard(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	// 创建临时切片进行排序
	tempPlayers := make([]*Player, 0, len(players))
	for _, player := range players {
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
			Rank:  i + 1,
			Name:  player.Name,
			Address: maskAddress(player.Address),
			Score: player.Score,
		}
		entries = append(entries, entry)
		
		// 只返回前20名
		if len(entries) >= 20 {
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"entries": entries,
		"total_players": len(players),
	})
}

// getPlayerInfo 获取玩家信息
func getPlayerInfo(w http.ResponseWriter, r *http.Request) {
	address := r.URL.Query().Get("address")
	if address == "" {
		http.Error(w, "Address parameter required", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	player, exists := players[address]
	if !exists {
		http.Error(w, "Player not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"player":  player,
	})
}

// maskAddress 将地址中间部分替换为省略号
func maskAddress(address string) string {
	if len(address) < 10 {
		return address
	}
	return address[:6] + "..." + address[len(address)-4:]
}