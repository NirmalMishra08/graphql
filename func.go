package main

import (
	"context"
	"graphql/graph/model"
	"time"
)

func (r *queryResolver) Users(ctx context.Context) ([]*model.User, error) {

	startTime = time.Now().UnixMilli()
	queryCount = 0

	rows, _ := r.db.Query("SELECT id, name FROM users")

	var users []*model.User

	for rows.Next() {
		var u model.User
		rows.Scan(&u.ID, &u.Name)

		// ❌ IMPORTANT: this will cause N+1
		u.Posts = getPostsByUser(r.db, u.ID)

		users = append(users, &u)
	}

	return users, nil
}
