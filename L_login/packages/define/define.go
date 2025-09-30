package define

import "go.mongodb.org/mongo-driver/bson/primitive"

type DB_User struct {
	ID             primitive.ObjectID `bson:"_id"`
	Username       string             `bson:"Username"`
	Email          string             `bson:"Email"`
	PasswordHashed string             `bson:"PasswordHashed"`
	Iterations     int                `bson:"Iterations"`
	Salt           string             `bson:"Salt"`
}

type DB_User_nonid struct {
	Username       string `bson:"Username"`
	Email          string `bson:"Email"`
	PasswordHashed string `bson:"PasswordHashed"`
	Iterations     int    `bson:"Iterations"`
	Salt           string `bson:"Salt"`
}
