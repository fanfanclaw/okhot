package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// 获取端口号，默认为8080
	port := "8080"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	// 设置路由
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 提供当前目录下的静态文件
		http.ServeFile(w, r, "index.html")
	})

	// 提供其他静态资源
	fs := http.FileServer(http.Dir("."))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	fmt.Printf("🚀 Web服务器启动成功!\n")
	fmt.Printf("🌐 访问地址: http://localhost:%s\n", port)
	fmt.Printf("📌 请确保防火墙允许相应端口访问\n")

	// 启动服务器，绑定到所有网络接口
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, nil))
}