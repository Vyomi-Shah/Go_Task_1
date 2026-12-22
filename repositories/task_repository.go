package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"realm1-task-api/models"
)

type TaskRepository interface {
	Create(ctx context.Context, task models.Task) error
	GetAll(ctx context.Context, userID primitive.ObjectID) ([]models.Task, error)
	GetByID(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID) (models.Task, error)
	Update(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID, updates bson.M) (models.Task, error)
	Delete(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID) (bool, error)
}

type MongoTaskRepository struct {
	collection *mongo.Collection
}

func NewTaskRepository(collection *mongo.Collection) TaskRepository {
	return &MongoTaskRepository{collection: collection}
}

func (r *MongoTaskRepository) Create(ctx context.Context, task models.Task) error {
	_, err := r.collection.InsertOne(ctx, task)
	return err
}

func (r *MongoTaskRepository) GetAll(ctx context.Context, userID primitive.ObjectID) ([]models.Task, error) {
	cursor, err := r.collection.Find(
		ctx,
		bson.M{"user_id": userID},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	tasks := make([]models.Task, 0)
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *MongoTaskRepository) GetByID(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID) (models.Task, error) {
	var task models.Task
	err := r.collection.FindOne(ctx, bson.M{
		"_id":     taskID,
		"user_id": userID,
	}).Decode(&task)
	return task, err
}

func (r *MongoTaskRepository) Update(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID, updates bson.M) (models.Task, error) {
	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": taskID, "user_id": userID},
		bson.M{"$set": updates},
	)
	if err != nil {
		return models.Task{}, err
	}

	return r.GetByID(ctx, taskID, userID)
}

func (r *MongoTaskRepository) Delete(ctx context.Context, taskID primitive.ObjectID, userID primitive.ObjectID) (bool, error) {
	result, err := r.collection.DeleteOne(ctx, bson.M{
		"_id":     taskID,
		"user_id": userID,
	})
	if err != nil {
		return false, err
	}
	return result.DeletedCount > 0, nil
}
