package repository

import (
	"context"
	"fmt"
	golang_database "golang-database"
	"golang-database/entity"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestCommentInsert(t *testing.T) {
	commentRepository := NewCommentRepositoryImpl(golang_database.GetConnection())

	ctx := context.Background()

	comment := entity.Comments{
		Comment: "Test Repo",
	}

	insert, err := commentRepository.Insert(ctx, comment)
	if err != nil {
		panic(err)
	}
	fmt.Println(insert)
}

func TestCommentFindById(t *testing.T) {
	commentRepository := NewCommentRepositoryImpl(golang_database.GetConnection())

	ctx := context.Background()

	comment, err := commentRepository.FindById(ctx, int32(43))
	if err != nil {
		panic(err)
	}
	fmt.Println(comment)

}
func TestCommentFindAll(t *testing.T) {
	commentRepository := NewCommentRepositoryImpl(golang_database.GetConnection())
	ctx := context.Background()

	comments, err := commentRepository.FindAll(ctx)
	if err != nil {
		panic(err)
	}
	for _, comments := range comments {
		fmt.Println(comments)
	}
}
