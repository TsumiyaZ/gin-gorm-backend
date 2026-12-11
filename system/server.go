package system

import (
	"log"
	"os"

	"go-api/controller"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func StartServer() {
	// โหลด Environment Variables จากไฟล์ .env
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	// ตั้งค่าโหมดการทำงานของ Gin (เช่น debug หรือ release)
	gin.SetMode(os.Getenv("GIN_MODE"))

	// เริ่มใช้งาน Gin Router
	router := gin.Default()
	// ปิดคำเตือนเรื่อง Trusted Proxies เพื่อความปลอดภัย
	router.SetTrustedProxies(nil)

	// สร้าง Route แบบง่ายๆ เอาไว้เทสระบบ
	router.GET("/ping", ping)
	// สร้าง Route สำหรับการ Authenticate
	controller.AuthController(router)
	controller.UserController(router)

	// ดึงพอร์ตที่ต้องการใช้งาน
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server is running on port %s", port)
	router.Run(":" + port)
}

// ฟังก์ชันตอบกลับหน้าต่างแชทเพื่อตรวจสอบสถานะเซิร์ฟเวอร์
func ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}
