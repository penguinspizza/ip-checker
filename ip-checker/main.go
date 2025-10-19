package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

var (
	basicAuthUsername string
	basicAuthPassword string
)

// getGlobalIPは api.ipify.org を使用してグローバルIPアドレスを取得します。
func getGlobalIP() (string, error) {
	resp, err := http.Get("https://api.ipify.org")
	if err != nil {
		return "", fmt.Errorf("外部IP取得サービスへのリクエストに失敗しました: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("外部IP取得サービスがエラーを返しました (ステータスコード: %d)", resp.StatusCode)
	}

	ipBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("レスポンスボディの読み取りに失敗しました: %w", err)
	}
	return string(ipBytes), nil
}

// ipHandlerは取得したグローバルIPアドレスをプレーンテキストで返します。
func ipHandler(w http.ResponseWriter, r *http.Request) {
	ip, err := getGlobalIP()
	if err != nil {
		log.Printf("エラー: グローバルIPアドレスの取得に失敗しました: %v", err)
		http.Error(w, "グローバルIPアドレスの取得に失敗しました。", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, ip)
	log.Printf("IPアドレス %s を %s (認証済み) に提供しました。", ip, r.RemoteAddr)
}

// basicAuthMiddleware は Basic 認証を行うミドルウェアです。
func basicAuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "認証が必要です", http.StatusUnauthorized)
			log.Printf("認証ヘッダーなし、401 Unauthorized を返しました: %s", r.RemoteAddr)
			return
		}

		// "Basic " プレフィックスを確認・削除
		if !strings.HasPrefix(authHeader, "Basic ") {
			http.Error(w, "不正な認証ヘッダー形式です", http.StatusBadRequest) // RFC 7617では401を推奨する場合もあるが、ここでは400とする
			log.Printf("不正な認証ヘッダー形式 (プレフィックスなし): %s", r.RemoteAddr)
			return
		}
		encodedCredentials := strings.TrimPrefix(authHeader, "Basic ")

		decodedCredentials, err := base64.StdEncoding.DecodeString(encodedCredentials)
		if err != nil {
			http.Error(w, "認証情報のデコードに失敗しました", http.StatusBadRequest)
			log.Printf("認証情報のデコード失敗: %s, %v", r.RemoteAddr, err)
			return
		}

		credentials := strings.SplitN(string(decodedCredentials), ":", 2)
		if len(credentials) != 2 {
			http.Error(w, "不正な認証情報形式です", http.StatusBadRequest)
			log.Printf("不正な認証情報形式 (コロン区切りでない): %s", r.RemoteAddr)
			return
		}

		username := credentials[0]
		password := credentials[1]

		if username == basicAuthUsername && password == basicAuthPassword {
			log.Printf("ユーザー '%s' の認証に成功しました: %s", username, r.RemoteAddr)
			next.ServeHTTP(w, r) // 認証成功、次のハンドラへ
		} else {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "認証に失敗しました", http.StatusUnauthorized)
			log.Printf("認証失敗: ユーザー名 '%s', IP %s", username, r.RemoteAddr)
		}
	}
}

func main() {
	// 環境変数からBasic認証のユーザー名とパスワードを読み込む
	basicAuthUsername = os.Getenv("BASIC_AUTH_USERNAME")
	basicAuthPassword = os.Getenv("BASIC_AUTH_PASSWORD")

	// ユーザー名またはパスワードが設定されていなければエラー終了
	if basicAuthUsername == "" || basicAuthPassword == "" {
		log.Fatal("エラー: 環境変数 BASIC_AUTH_USERNAME および BASIC_AUTH_PASSWORD の両方を設定してください。")
	}
	log.Printf("Basic認証が有効です。ユーザー名: %s", basicAuthUsername)

	// ipHandlerをbasicAuthMiddlewareでラップして認証を強制
	http.HandleFunc("/", basicAuthMiddleware(ipHandler))

	const port = "8080" // ポート番号は8080に固定
	log.Printf("IP確認サーバをポート %s で起動します...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("サーバの起動に失敗しました: %s\n", err)
	}
}

