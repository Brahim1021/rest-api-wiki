package main

import (
	"github.com/gin-gonic/gin"
	"github.com/intocode/rest-api-wiki/articles"
)

func main() {
	r := gin.Default()

	r.GET("", GetAllArticles)
	r.GET("", GetArticleByID)
	r.POST("", CreateArticle)
	r.PATCH("", UpdateArticle)
	r.DELETE("", DeleteArticle)

	r.Run(":8080")
}

func GetAllArticles(ctx *gin.Context) {
	articlesList, err := articles.GetAll()

	// допиши код, чтобы он соответствовал заявленному REST API
}

func GetArticleByID(ctx *gin.Context) {
	id := ctx.Param("id")

	article, err := articles.GetByID(id)

	// допиши код, чтобы он соответствовал заявленному REST API
}

func CreateArticle(ctx *gin.Context) {
	// тут должна быть переменная, которая будет содержать тело запроса
	// подсказка: посмотри в сторону ctx.ShouldBindJSON(&req)

	article, err := articles.Add(req.Title, req.Description)

	// здесь должна быть обработка ошибки и выдача объекта созданной записи
}

func UpdateArticle(ctx *gin.Context) {
	id := ctx.Param("id")

	// тут также нужно забрать данные из тела запроса, чтобы понимать что юзер хочет добавить

	article, err := articles.Update(id, req.Title, req.Description)

	// здесь должна быть обработка ошибки и выдача объекта обновленной записи
}

func DeleteArticle(ctx *gin.Context) {
	id := ctx.Param("id")

	// удали запись и верни ответ, который ожидается по REST API
}
