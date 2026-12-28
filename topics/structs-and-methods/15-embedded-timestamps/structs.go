//go:build !solution

package exercise

// Timestamps records when something was created and last changed, in Unix seconds.
type Timestamps struct {
	CreatedAt int64
	UpdatedAt int64
}

// Touch sets UpdatedAt to now.
func (t *Timestamps) Touch(now int64) {
	// TODO: implement
}

// Post embeds Timestamps, so its fields and methods are promoted to Post.
type Post struct {
	Timestamps
	Title string
}

// Age returns how many seconds have passed since the post was created: now minus CreatedAt.
func (p Post) Age(now int64) int64 {
	// TODO: implement
	return 0
}
