package repository

import (
	"context"
	"database/sql"
	"errors"
	"golang-database/entity"
	"strconv"
)

type commentRepositoryImpl struct {
	DB *sql.DB
}

func NewCommentRepositoryImpl(db *sql.DB) CommentRepository {
	return &commentRepositoryImpl{DB: db}
}

func (repository *commentRepositoryImpl) Insert(ctx context.Context, comment entity.Comments) (entity.Comments, error) {
	query := "INSERT INTO comments(comment) VALUES(?)"
	result, err := repository.DB.ExecContext(ctx, query, comment.Comment)
	if err != nil {
		return comment, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return comment, err
	}
	comment.Id = int32(id)
	return comment, nil
}

func (repository *commentRepositoryImpl) FindById(ctx context.Context, id int32) (entity.Comments, error) {
	query := "SELECT id,comment FROM comments WHERE id = ?"
	rows, err := repository.DB.QueryContext(ctx, query, id)
	comment := entity.Comments{}
	if err != nil {
		return comment, err
	}
	defer rows.Close()
	if rows.Next() {
		rows.Scan(&comment.Id, &comment.Comment)
		return comment, nil
	} else {
		return comment, errors.New("id " + strconv.Itoa(int(id)) + "not found")
	}
}

func (repository *commentRepositoryImpl) FindAll(ctx context.Context) ([]entity.Comments, error) {
	query := "SELECT id,comment FROM comments "
	rows, err := repository.DB.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var comments = []entity.Comments{}
	for rows.Next() {
		comment := entity.Comments{}
		rows.Scan(&comment.Id, &comment.Comment)
		comments = append(comments, comment)
	}
	return comments, nil

}
