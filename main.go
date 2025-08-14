//package main
//
//import (
//	"github.com/gin-gonic/gin"
//	"log"
//	"net/http"
//	"time"
//)

//	func main() {
//		//router := gin.Default()
//		//router.GET("/", func(ctx *gin.Context) {
//		//	ctx.JSON(200, gin.H{
//		//		"message": "Hello ....",
//		//	})
//		//})
//		//router.GET("/name/:name", func(ctx *gin.Context) {
//		//	username := ctx.Param("name")
//		//	ctx.JSON(200, gin.H{
//		//		"username": username,
//		//	})
//		//})
//		//router.Run(":8000")
//
// }
//
//package main
//
//import (
//	"log"
//	"net/http"
//	"time"
//
//	"github.com/gin-gonic/gin"
//)
//
//type Person struct {
//	Name     string    `form:"name"`
//	Address  string    `form:"address"`
//	Birthday time.Time `form:"birthday" time_format:"2006-01-02" time_utc:"1"`
//}
//
//func main() {
//	route := gin.Default()
//	route.GET("/testing", startPage)
//	route.GET("/testing/:name", handler)
//	route.Run(":8085")
//}
//func handler(c *gin.Context) {
//	user := c.Param("name")
//	c.JSON(http.StatusOK, gin.H{"user": user})
//}
//func startPage(c *gin.Context) {
//	var person Person
//	err := c.ShouldBind(&person)
//	if err != nil {
//		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
//		return
//	}
//
//	log.Println(person.Name)
//	log.Println(person.Address)
//	log.Println(person.Birthday)
//
//	c.String(200, "Success")
//}

//
//package main
//
//import "fmt"
//
//type person struct {
//	name string
//	age  int
//}
//
//func newperson(name string) *person {
//	p := person{name: name}
//	p.age = 40
//	return &p
//}
//
//func main() {
//	fmt.Println(person{"anjana", 12})
//	fmt.Println(person{name: "aklhila", age: 12})
//	fmt.Println(newperson("0kii"))
//	s := person{name: "anu", age: 12}
//	fmt.Println(s.age)
//}
//
//package main
//
//import (
//	"fmt"
//)
//
//func main() {
//	m := make(map[string]int)
//	n := map[string]int{"age": 1, "phone": 89098}
//	fmt.Println(n)
//	m["A1"] = 1
//	m["A2"] = 2
//	fmt.Println(m)
//	delete(m, "A1")
//	fmt.Println(m)
//	fmt.Println(len(m))
//}
//
//package main
//
//import "github.com/gin-gonic/gin"
//
//func main() {
//	r := gin.Default()
//	api := r.Group("/api")
//	{
//		api.GET("/ping", func(c *gin.Context) {
//			c.JSON(200, gin.H{
//				"message": "hello world",
//			})
//		})
//		users := api.Group("/users")
//		{
//			users.GET("/", func(ctx *gin.Context) {
//				ctx.JSON(200, gin.H{
//					"message": "hello users",
//				})
//			})
//			users.GET("/:id", func(ctx *gin.Context) {
//				usr := ctx.Param("id")
//				ctx.JSON(200, gin.H{
//					"message": usr,
//				})
//			})
//		}
//	}
//	r.Run(":8000")
//
//}

package main

import (
	"gin-server/api"
	"gin-server/connectDB"
	"gin-server/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

func init() {
	logrus.SetFormatter(&logrus.JSONFormatter{})
	hook := utils.ContextHook{
		Entrykey: "traceid",
	}
	logrus.AddHook(&hook)
}
func UserMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tID := uuid.New()
		c.Set("traceid", tID.String())
		c.Next()

	}
}

//func generate(nums ...int) <-chan int {
//	out := make(chan int)
//	go func() {
//		for _, num := range nums {
//			out <- num
//		}
//		close(out)
//	}()
//	return out
//}
//
//func sq(in <-chan int) <-chan int {
//	out := make(chan int)
//	go func() {
//		for num := range in {
//			out <- num * num
//		}
//		close(out)
//	}()
//	return out
//}

func main() {
	r := gin.Default()
	r.Use(UserMiddleware())
	connectDB.ConnectDB()
	api.Routes(r)
	r.Run(":8080")

	//msgchannel := make(chan string)
	//
	//go func() {
	//	msgchannel <- "helo from anjana"
	//}()
	//msg := <-msgchannel
	//
	//fmt.Println(msg, "receeinved")

	//arr := []int{}
	//counter := 0
	//var wg sync.WaitGroup
	//var mutex sync.Mutex
	//
	//for i := 0; i <= 1000; i++ {
	//	wg.Add(1)
	//
	//	go func() {
	//		mutex.Lock()
	//		counter++
	//		mutex.Unlock()
	//		//fmt.Println(counter)
	//		wg.Done()
	//	}()
	//}
	//
	//wg.Wait()
	//fmt.Println(counter, "str")
	//

	//	var wg sync.WaitGroup
	//
	//	for i := 0; i < 1000; i++ {
	//		wg.Add(1)
	//		go increment(&wg)
	//	}
	//	wg.Wait()
	//	fmt.Println("print", counter)
	//}
	//
	//var counter int
	//var mutex sync.Mutex
	//
	//func increment(wg *sync.WaitGroup) {
	//	mutex.Lock()
	//	counter++
	//	mutex.Unlock()
	//	wg.Done()

	//var wg sync.WaitGroup
	//semaforce := make(chan struct{}, 3)
	//for i := 1; i <= 10; i++ {
	//	wg.Add(1)
	//	go func(id int) {
	//
	//		semaforce <- struct{}{}
	//		fmt.Println(`loop started`, id)
	//		time.Sleep(2 * time.Second)
	//		fmt.Println(`loop ended `, id)
	//		defer wg.Done()
	//		<-semaforce
	//	}(i)
	//
	//}
	//wg.Wait()
	//fmt.Println(`loop done`)

	//go pipeline
	//for n := range sq(sq(generate(2, 3))) {
	//	fmt.Println(n)
	//}

}
