package main

type User struct {
	ID   int
	Name string
}

type Shard struct {
	ID    int
	Users map[int]User
}

func NewShard(id int) *Shard {
	return &Shard{
		ID:    id,
		Users: make(map[int]User),
	}
}

func (s *Shard) Insert(user User) {
	s.Users[user.ID] = user
}

func (s *Shard) GetUser(userID int) (User, bool) {
	user, exists := s.Users[userID]
	return user, exists
}
