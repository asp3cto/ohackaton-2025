-- name: CreateFriendship :exec
INSERT INTO friendships (user_id, friend_id, created_at)
VALUES (@user_id, @friend_id, @created_at),
       (@friend_id, @user_id, @created_at);