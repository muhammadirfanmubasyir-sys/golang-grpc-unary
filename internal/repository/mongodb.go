package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type personDoc struct {
	ID          int32     `bson:"id"`
	Name        string    `bson:"name"`
	Email       string    `bson:"email"`
	PhoneNumber string    `bson:"phone_number"`
	CreatedAt   time.Time `bson:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at"`
}

type counterDoc struct {
	ID string `bson:"_id"`
	Seq int32 `bson:"seq"`
}

type MongoRepository struct {
	logger     zerolog.Logger
	client     *mongo.Client
	dbName     string
	collection *mongo.Collection
	counters   *mongo.Collection
}

func NewMongoRepository(ctx context.Context, logger zerolog.Logger, uri, dbName string) (*MongoRepository, error) {
	if uri == "" {
		return nil, fmt.Errorf("mongodb uri is required")
	}
	if dbName == "" {
		dbName = "persondb"
	}

	clientOpts := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(100).
		SetMinPoolSize(10).
		SetMaxConnIdleTime(30 * time.Second).
		SetConnectTimeout(5 * time.Second).
		SetRetryWrites(true).
		SetRetryReads(true)

	client, err := mongo.Connect(clientOpts)
	if err != nil {
		return nil, fmt.Errorf("failed to create mongo client: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("failed to ping mongodb: %w", err)
	}

	collection := client.Database(dbName).Collection("persons")
	counters := client.Database(dbName).Collection("counters")

	r := &MongoRepository{
		logger:     logger,
		client:     client,
		dbName:     dbName,
		collection: collection,
		counters:   counters,
	}

	if err := r.ensureIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("failed to create indexes: %w", err)
	}

	r.logger.Info().Str("database", dbName).Msg("mongodb repository initialized")

	return r, nil
}

func NewMongoRepositoryWithRetry(ctx context.Context, logger zerolog.Logger, uri, dbName string, maxRetries int) (*MongoRepository, error) {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		repo, err := NewMongoRepository(ctx, logger, uri, dbName)
		if err == nil {
			return repo, nil
		}
		lastErr = err
		logger.Warn().
			Int("attempt", i+1).
			Int("max_retries", maxRetries).
			Err(err).
			Msg("failed to connect to mongodb, retrying...")

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(i+1) * time.Second):
		}
	}
	return nil, fmt.Errorf("failed to connect to mongodb after %d retries: %w", maxRetries, lastErr)
}

func (r *MongoRepository) ensureIndexes(ctx context.Context) error {
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	_, err := r.collection.Indexes().CreateOne(ctx, indexModel)
	return err
}

func (r *MongoRepository) getNextID(ctx context.Context) (int32, error) {
	filter := bson.M{"_id": "person_id"}
	update := bson.M{"$inc": bson.M{"seq": 1}}
	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var result counterDoc
	err := r.counters.FindOneAndUpdate(ctx, filter, update, opts).Decode(&result)
	if err != nil {
		return 0, fmt.Errorf("failed to get next id: %w", err)
	}
	return result.Seq, nil
}

func (r *MongoRepository) Create(ctx context.Context, name, email, phone string) (*Person, error) {
	nextID, err := r.getNextID(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	doc := personDoc{
		ID:          nextID,
		Name:        name,
		Email:       email,
		PhoneNumber: phone,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err = r.collection.InsertOne(ctx, doc)
	if err != nil {
		return nil, fmt.Errorf("failed to insert person: %w", err)
	}

	r.logger.Info().
		Int32("id", nextID).
		Str("name", name).
		Str("email", email).
		Msg("person created in mongodb")

	return &Person{
		ID:          nextID,
		Name:        name,
		Email:       email,
		PhoneNumber: phone,
	}, nil
}

func (r *MongoRepository) GetByID(ctx context.Context, id int32) (*Person, error) {
	var doc personDoc
	err := r.collection.FindOne(ctx, bson.M{"id": id}).Decode(&doc)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find person: %w", err)
	}

	return &Person{
		ID:          doc.ID,
		Name:        doc.Name,
		Email:       doc.Email,
		PhoneNumber: doc.PhoneNumber,
	}, nil
}

func (r *MongoRepository) Update(ctx context.Context, id int32, name, email, phone string) error {
	update := bson.M{
		"$set": bson.M{
			"name":         name,
			"email":        email,
			"phone_number": phone,
			"updated_at":   time.Now(),
		},
	}

	result, err := r.collection.UpdateOne(ctx, bson.M{"id": id}, update)
	if err != nil {
		return fmt.Errorf("failed to update person: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrNotFound
	}

	r.logger.Info().
		Int32("id", id).
		Str("name", name).
		Str("email", email).
		Msg("person updated in mongodb")

	return nil
}

func (r *MongoRepository) Delete(ctx context.Context, id int32) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{"id": id})
	if err != nil {
		return fmt.Errorf("failed to delete person: %w", err)
	}

	if result.DeletedCount == 0 {
		return ErrNotFound
	}

	r.logger.Info().Int32("id", id).Msg("person deleted from mongodb")

	return nil
}

func (r *MongoRepository) Ping(ctx context.Context) error {
	return r.client.Ping(ctx, readpref.Primary())
}

func (r *MongoRepository) Close() error {
	if r.client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return r.client.Disconnect(ctx)
	}
	return nil
}
