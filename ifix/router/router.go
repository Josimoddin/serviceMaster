//***************************//
// Package Name: Router
// Date Of Creation: 09/01/2021
// Authour Name: Moloy Mondal
// History: N/A
// Synopsis: Roueter defination
// Functions: NewRouter,PostMiddleware,ThrowBlankResponse
// Global Variable: N/A
// Version: 1.0.0
//***************************//

package router

import (
	"fmt"
	"iFIX/ifix/entities"
	"iFIX/ifix/logger"
	"iFIX/ifix/utility"
	"log"
	"net/http"
	"strings"
)

// NewRouter method is used to map with path and handler
//
//	func NewRouter() {
//		for _, route := range routes {
//			if route.Method == "POST" {
//				http.Handle("/api"+route.Pattern, PostMiddleware(http.HandlerFunc(route.HandlerFunc)))
//			} else {
//				http.Handle("/api"+route.Pattern, GetMiddleware(http.HandlerFunc(route.HandlerFunc)))
//			}
//		}
//	}
func NewRouter() {
	for _, route := range routes {
		var handler http.Handler = http.HandlerFunc(route.HandlerFunc)

		// Wrap with POST/GET Middleware
		if route.Method == "POST" {
			handler = PostMiddleware(handler)
		} else {
			handler = GetMiddleware(handler)
		}

		// Skip TokenMiddleware for login endpoint
		if route.Pattern != "/login" {
			handler = TokenMiddleware(handler)
		}

		http.Handle("/api"+route.Pattern, handler)
	}
}

// PostMiddleware method is used to handle post method. No other method will not applied
func PostMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		// POST method checking. No other method will be allowed within this function
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
		w.Header().Set("Access-Control-Allow-Headers", "X-Requested-With,content-type, Authorization,Auth")
		w.Header().Set("Access-Control-Expose-Headers", "Autho")
		w.Header().Set("Cache-Control", "no-cache,no-store")
		if req.Method != "POST" {
			log.Println(req.Method + "is called in " + req.URL.Path)
			entities.ThrowJSONResponse(entities.NotPostMethodResponse(), w)
			return
		}
		next.ServeHTTP(w, req)
	})
}

// GetMiddleware method is used to handle post method. No other method will not applied
func GetMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		// POST method checking. No other method will be allowed within this function
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
		w.Header().Set("Access-Control-Allow-Headers", "X-Requested-With,content-type, Authorization,Auth")
		w.Header().Set("Access-Control-Expose-Headers", "Autho")
		w.Header().Set("Cache-Control", "no-cache,no-store")
		if req.Method != "GET" {
			log.Println(req.Method + "is called in " + req.URL.Path)
			entities.ThrowJSONResponse(entities.NotPostMethodResponse(), w)
			return
		}
		next.ServeHTTP(w, req)
	})
}
func TokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		authHeader := req.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
			return
		}
		fmt.Println("Authorization header:", authHeader)
		// Expect header format: "Bearer <token>"
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Validate token
		claims, success, err, errtype := utility.ValidateToken(tokenString)
		fmt.Println("claims:", claims, "success:", success, "err:", err, "errtype:", errtype)

		if !success {
			log.Print("Token error:", err, errtype)
			logger.Log.Print("Token error:", err, errtype)

			// Optional token refresh logic (enable if needed)
			/*
				if errtype == 2 && claims.ExpiresAt < time.Now().Unix() {
					log.Print("Token expired, generating new token")
					tokenString, tokErr := utility.CreateToken(claims.Userid)
					if tokErr != nil {
						http.Error(w, "Unauthorized", http.StatusUnauthorized)
						return
					}
					w.Header().Set("Autho", tokenString)
				} else {
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
			*/

			// Without refresh logic
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Token is valid, continue
		next.ServeHTTP(w, req)
	})
}

func ThrowBlankResponse(w http.ResponseWriter, req *http.Request) {
	entities.ThrowJSONResponse(entities.BlankPathCheckResponse(), w)
}
