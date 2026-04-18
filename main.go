package main

import("github.com/gin-gonic/gin"
       "github.com/golang-jwt/jwt/v5"
	   "github.com/redis/go-redis/v9"
       "context"
	   "net/http"
	   "time"
	    "fmt"
)

var ctx = context.Background()
var rdb *redis.Client
var jwtSecret = []byte("supersecretkey")
func main(){
    // Connect to Redis
     rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	 })

	 router := gin.Default()

    router.POST("/login", loginHandler)
    router.GET("/profile", authMiddleware, profileHandler)
    router.POST("/logout", authMiddleware, logoutHandler)
     router.Run(":8080")
}

// ---- Handlers ------

func loginHandler(c *gin.Context){
	var creds struct{
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.BindJSON(&creds);err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid request"})
		return
	}
     fmt.Println("username is",creds.Username,"password is",creds.Password)
	// Dummy check(replace with DB )
	if creds.Username != "admin" || creds.Password != "password"{
		  c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
	}

	//Create JWT with 24h expiry
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,jwt.MapClaims{
		"user":creds.Username,
		"exp":time.Now().Add(24 * time.Hour).Unix(),
	})
	tokenStr, _ := token.SignedString(jwtSecret)
     fmt.Println("tokenStr is",tokenStr)
	// Store session in Redis with 20m TTL
	sessionKey := "session:" + creds.Username
	fmt.Println("sessionKey is",sessionKey)
	rdb.Set(ctx,sessionKey,tokenStr,2 * time.Minute)
	c.JSON(http.StatusOK,gin.H{"token":tokenStr})
} 

func profileHandler(c *gin.Context){
	user := c.GetString("user")
	c.JSON(http.StatusOK,gin.H{"message":"Welcome "+user})
}

func logoutHandler(c *gin.Context){
	user := c.GetString("user")
	rdb.Del(ctx,"session:"+user)
	c.JSON(http.StatusOK,gin.H{"message":"Logged Out Succesfully"})
}

// ----- Middleware ------
func authMiddleware(c *gin.Context) {
    tokenStr := c.GetHeader("Authorization")
    if tokenStr == "" {
        c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
        return
    }
   fmt.Println("Authorization header received:", tokenStr)

    // Parse JWT
    token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
        return jwtSecret, nil
    })
    if err != nil || !token.Valid {
        c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
        return
    }

    claims := token.Claims.(jwt.MapClaims)
    user := claims["user"].(string)

    // Check Redis session
    _, err = rdb.Get(ctx, "session:"+user).Result()
    if err == redis.Nil {
        c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session expired"})
        return
    } else if err != nil {
        c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Redis error"})
        return
    }

    // Refresh TTL
    rdb.Expire(ctx, "session:"+user, 2*time.Minute)

    c.Set("user", user)
    c.Next()
}
