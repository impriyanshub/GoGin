package user

// User Entity
type User struct {
	id   string `xorm:"varchar(255) notnull"`
	name string `xorm:"varchar(500) notnull"`
}
