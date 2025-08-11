//What is GIn
//How to use/install GIN
//GIN basics
//ROuting with GIn ie GET and POST
//Handle query string with GIN
//Handle Url parameters with GIN

//2.
//Custom HTTP configuration with GIN
//Route Grouping in GIN
//Using Basic Auth functionality with GIN

package main

import (
	"io"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()
	router.GET("/getData", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"data": "Hi, I am GIN framework",
		})

	})
	router.POST("/postData/", postData)
	router.GET("/getQueryString", getQueryString)
	router.GET("/getUrlData", getUrlData)
	router.Run()
}

// @RequestParam
// exampleUrl: http://localhost:8080/getQueryString?name=Mark&age=20
func getQueryString(c *gin.Context) {
	name := c.Query("name")
	age := c.Query("age")
	c.JSON(200, gin.H{
		"data": "Hi I am in QueryString method",
		"name": name,
		"age":  age,
	})
}

// @PathVariable
// exampleUrl: http://localhost:8080/getUrlData/Mark/20
func getUrlData(c *gin.Context) {
	name := c.Param("name")
	age := c.Param("age")
	c.JSON(200, gin.H{
		"data": "Hi I am in getUrlData method",
		"name": name,
		"age":  age,
	})
}

func postData(c *gin.Context) {
	body := c.Request.Body
	value, _ := io.ReadAll(body)
	c.JSON(200, gin.H{
		"data":     "POST Method!",
		"bodyData": string(value),
	})
}
