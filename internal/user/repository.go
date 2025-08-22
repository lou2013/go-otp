package user

import (
	"context"
	"errors"
	"go-otp/config"
	"log"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type RepositoryConfigurationFunction func(u *userRepository) error

type userRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(cfgs ...RepositoryConfigurationFunction) (*userRepository, error) {
	ur := &userRepository{}
	for _, cfg := range cfgs {
		if err := cfg(ur); err != nil {
			return nil, err
		}
	}
	return ur, nil
}

func WithCollection(col *mongo.Collection) RepositoryConfigurationFunction {
	return func(u *userRepository) error {
		u.collection = col
		return nil
	}
}

func (r *userRepository) CreateUser(ctx context.Context, user *User) (*User, error) {
	user.UpdatedAt = time.Now().UTC()

	res, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		return nil, err
	}

	user.ID = res.InsertedID.(primitive.ObjectID)

	return user, nil
}

func (r *userRepository) GetUserByID(ctx context.Context, id string) (*User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrInvalidID(err)
	}

	var user User
	filter := bson.M{"_id": objectID}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(config.Env.ReqTimeout.Timeout)*time.Second)
	defer cancel()

	err = r.collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrUserNotFound(err)
		}
		slog.Error("ERROR: failed to get user by id %s: %v", id, err)
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetUserByPhone(ctx context.Context, phone string) (*User, error) {
	var user User
	filter := bson.M{"phone": phone}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(config.Env.ReqTimeout.Timeout)*time.Second)
	defer cancel()

	err := r.collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrUserNotFound(nil)
		}
		slog.Error("ERROR: failed to get user by %s: %v", filter["phone"], err)
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindAll(ctx context.Context, limit, offset int64, search string) ([]User, error) {
	findOptions := options.Find()
	findOptions.SetLimit(limit)
	findOptions.SetSkip(offset)

	filter := bson.M{}
	if search != "" {
		filter = bson.M{
			"$or": []bson.M{
				{"phone": bson.M{"$regex": search, "$options": "i"}},
			},
		}
	}

	// The first argument to Find() is the filter.
	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		log.Printf("ERROR: failed to find users: %v", err)
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []User
	if err = cursor.All(ctx, &users); err != nil {
		log.Printf("ERROR: failed to decode users: %v", err)
		return nil, err
	}

	return users, nil
}
