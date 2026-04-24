package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Nerzal/gocloak/v13"
	"github.com/golang-jwt/jwt/v5"
	"gopkg.in/yaml.v2"
)

type Config struct {
	Keycloak struct {
		URL          string `yaml:"url"`
		Realm        string `yaml:"realm"`
		ClientID     string `yaml:"client_id"`
		ClientSecret string `yaml:"client_secret"`
		AdminUser    string `yaml:"admin_username"`
		AdminPass    string `yaml:"admin_password"`
	} `yaml:"keycloak"`
}

var (
	client *gocloak.GoCloak
	cfg    Config
)

func init() {
	configFile, err := os.ReadFile("config/keycloak.yaml")
	if err != nil {
		log.Fatal("Error reading config file:", err)
	}

	err = yaml.Unmarshal(configFile, &cfg)
	if err != nil {
		log.Fatal("Error parsing config:", err)
	}

	client = gocloak.NewClient(cfg.Keycloak.URL)
}

func main() {
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/protected", authMiddleware(protectedHandler))
	http.HandleFunc("/admin", adminMiddleware(adminHandler))

	fmt.Println("Server started at http://localhost:8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	username := "admin"
	password := "admin"

	token, err := client.Login(ctx,
		cfg.Keycloak.ClientID, cfg.Keycloak.ClientSecret,
		cfg.Keycloak.Realm,
		username, password)
	if err != nil {
		http.Error(w, "Login failed: "+err.Error(), http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"access_token":  token.AccessToken,
		"refresh_token": token.RefreshToken,
		"expires_in":    token.ExpiresIn,
	})
}
func protectedHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Hello from protected endpoint",
		"user":    claims["preferred_username"],
		"email":   claims["email"],
	})
}
func adminHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Hello admin!",
		"user":    claims["preferred_username"],
		"roles":   claims["realm_access"],
	})
}
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
			return
		}

		tokenString := authHeader[len("Bearer "):]
		ctx := context.Background()

		// #### 验证令牌
		token, claims, err := client.DecodeAccessToken(ctx, tokenString, cfg.Keycloak.Realm)
		if err != nil {
			http.Error(w, "Invalid token: "+err.Error(), http.StatusUnauthorized)
			return
		}
		if !token.Valid {
			http.Error(w, "Token is not valid", http.StatusUnauthorized)
			return
		}
		fmt.Println("------------", claims)

		// #### 记录用户信息
		ctxWithUser := context.WithValue(r.Context(), "user", token)
		next.ServeHTTP(w, r.WithContext(ctxWithUser))
	}
}
func adminMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value("user").(*jwt.Token)
		claims := user.Claims.(jwt.MapClaims)

		// 检查是否有admin角色
		realmAccess, ok := claims["realm_access"].(map[string]interface{})
		if !ok {
			http.Error(w, "No realm access information", http.StatusForbidden)
			return
		}

		roles, ok := realmAccess["roles"].([]interface{})
		if !ok {
			http.Error(w, "No roles information", http.StatusForbidden)
			return
		}

		hasAdmin := false
		for _, role := range roles {
			if role == "admin" {
				hasAdmin = true
				break
			}
		}

		if !hasAdmin {
			http.Error(w, "Requires admin role", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
func Abc() {
	client := gocloak.NewClient("https://mycool.keycloak.instance")
	ctx := context.Background()
	token, err := client.LoginAdmin(ctx, "user", "password", "realmName")
	if err != nil {
		panic("Something wrong with the credentials or url")
	}

	user := gocloak.User{
		FirstName: gocloak.StringP("Bob"),
		LastName:  gocloak.StringP("Uncle"),
		Email:     gocloak.StringP("something@really.wrong"),
		Enabled:   gocloak.BoolP(true),
		Username:  gocloak.StringP("CoolGuy"),
	}

	_, err = client.CreateUser(ctx, token.AccessToken, "realm", user)
	if err != nil {
		panic("Oh no!, failed to create user :(")
	}
}
