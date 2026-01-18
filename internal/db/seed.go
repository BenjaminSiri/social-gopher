package db

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	"github.com/BenjaminSiri/social-gopher/internal/store"
)

var names = []string{
	"Alice", "Bob", "Charlie", "Diana", "Eve",
	"Frank", "Grace", "Hank", "Ivy", "Jack",
	"Kathy", "Leo", "Mona", "Nate", "Olivia",
	"Paul", "Quincy", "Rachel", "Steve", "Tina",
}

var fruits = []string{
	"Apple", "Banana", "Cherry", "Date", "Elderberry",
	"Fig", "Grape", "Honeydew", "Kiwi", "Lemon",
	"Mango", "Nectarine", "Orange", "Papaya", "Quince",
	"Raspberry", "Strawberry", "Tangerine", "Ugli Fruit", "Watermelon",
}

var titles = []string{
	"Hello World", "My First Post", "A Day in the Life", "Random Thoughts",
	"Tech Trends", "Travel Diaries", "Food Adventures", "Book Reviews",
	"Movie Nights", "Fitness Journey", "Music Vibes", "Art Inspirations",
	"Nature Walks", "Cityscapes", "Cultural Insights", "Historical Tales",
	"Science Discoveries", "Philosophical Musings", "Life Lessons", "Future Visions",
}

var contents = []string{
	"This is a sample post content.", "Exploring new ideas and concepts.",
	"Sharing my experiences and stories.", "Discussing the latest trends.",
	"Reflecting on personal growth and development.", "Highlighting interesting facts.",
	"Engaging with the community and audience.", "Providing insights and analysis.",
	"Celebrating achievements and milestones.", "Encouraging creativity and innovation.",
}

var tags = []string{
	"tech", "life", "travel", "food", "fitness",
	"music", "art", "nature", "science", "history",
	"philosophy", "culture", "books", "movies", "innovation",
}

var comments = []string{
	"Great post!", "Very informative.", "I enjoyed reading this.",
	"Thanks for sharing!", "Interesting perspective.", "Well written!",
	"I learned something new.", "Looking forward to more posts like this.",
	"Keep up the good work!", "This really resonated with me.",
}

func Seed(store store.Storage) {
	ctx := context.Background()

	users := generateUsers(100)
	for _, user := range users {
		if err := store.Users.Create(ctx, user); err != nil {
			log.Println("Creating user:", user.Username)
			return
		}
	}

	posts := generatePosts(users, 300)
	for _, post := range posts {
		if err := store.Posts.Create(ctx, post); err != nil {
			log.Println("Creating post:", post.Title)
			return
		}
	}

	comments := generateComments(users, posts, 500)
	for _, comment := range comments {
		if err := store.Comments.Create(ctx, comment); err != nil {
			log.Println("Creating comment on post ID:", comment.PostID)
			return
		}
	}

	log.Println("Database seeding completed successfully.")
}

func generateUsers(num int) []*store.User {
	users := make([]*store.User, num)
	for i := 0; i < num; i++ {
		users[i] = &store.User{
			Username: fmt.Sprintf("%s%s%d", names[i%len(names)], fruits[i%len(fruits)], i+1),
			Email:    fmt.Sprintf("%s%s%d@example.com", names[i%len(names)], fruits[i%len(fruits)], i+1),
			Password: "password123",
		}
	}
	return users
}

func generatePosts(users []*store.User, num int) []*store.Post {
	posts := make([]*store.Post, num)
	for i := 0; i < num; i++ {
		user := users[rand.Intn(len(users))]
		posts[i] = &store.Post{
			UserID:  user.ID,
			Title:   titles[rand.Intn(len(titles))],
			Content: contents[rand.Intn(len(contents))],
			Tags: []string{
				tags[rand.Intn(len(tags))],
				tags[rand.Intn(len(tags))],
				tags[rand.Intn(len(tags))],
			},
		}
	}
	return posts
}

func generateComments(users []*store.User, posts []*store.Post, num int) []*store.Comment {
	commentsList := make([]*store.Comment, num)
	for i := 0; i < num; i++ {
		user := users[rand.Intn(len(users))]
		post := posts[rand.Intn(len(posts))]
		commentsList[i] = &store.Comment{
			PostID:  post.ID,
			UserID:  user.ID,
			Content: comments[rand.Intn(len(comments))],
		}
	}
	return commentsList
}
