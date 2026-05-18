package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/intocode/rest-api-wiki/articles"
)

func main() {
	r := gin.Default()

	r.GET("/articles", GetAllArticles)
	r.GET("/articles/:id", GetArticleByID)
	r.POST("/articles", CreateArticle)
	r.PATCH("articles/:id", UpdateArticle)
	r.DELETE("/articles/1", DeleteArticle)
	fmt.Println(articles.UpdateArticle{})

	r.Run(":8080")
}

func GetAllArticles(ctx *gin.Context) {
	articlesList, err := articles.GetAll()
	if err != nil {
		ctx.JSON(500, gin.H{
			"error": err,
		})
		return
	}

	ctx.JSON(http.StatusOK, articlesList)

	// допиши код, чтобы он соответствовал заявленному REST API
}

func GetArticleByID(ctx *gin.Context) {
	id := ctx.Param("id")

	article, err := articles.GetByID(id)
	if err != nil{
		ctx.JSON(500, gin.H{
			"error": err,
		})
		return 
	}
	ctx.JSON(200, article)


	// допиши код, чтобы он соответствовал заявленному REST API
}

func CreateArticle(ctx *gin.Context) {
	var req articles.Article
	// тут должна быть переменная, которая будет содержать тело запроса
	// подсказка: посмотри в сторону ctx.ShouldBindJSON(&req)
	ctx.ShouldBindJSON(&req)

	article, err := articles.Add(req.Title, req.Description)
	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})
		return
	}

	ctx.JSON(200, article)
	// здесь должна быть обработка ошибки и выдача объекта созданной записи
}

func UpdateArticle(ctx *gin.Context) {
	id := ctx.Param("id")
	var req articles.UpdateArticle
	//req := articles.Article{}
	ctx.ShouldBindJSON(&req)

	// тут также нужно забрать данные из тела запроса, чтобы понимать что юзер хочет добавить

	article, err := articles.Update(id, req.Title, req.Description)
	

	if err != nil{
		ctx.JSON(500, gin.H{
			"error": err,
		})
		return
	}
	ctx.JSON(200, article)

	// здесь должна быть обработка ошибки и выдача объекта обновленной записи
}

func DeleteArticle(ctx *gin.Context) {
	id := ctx.Param("id")

	err := articles.Delete(id)

	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})
	}



	// удали запись и верни ответ, который ожидается по REST API
}
