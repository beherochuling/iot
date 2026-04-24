package g

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	milvus "github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

func TestDatabasePostgresPq(t *testing.T) {
	connStr := "user=username dbname=yourdbname sslmode=disable password=yourpassword"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			panic(err)
		}
	}(db)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS conditions (
			time        TIMESTAMPTZ       NOT NULL,
			location    TEXT              NOT NULL,
			temperature DOUBLE PRECISION  NULL,
			humidity    DOUBLE PRECISION  NULL
		)
	`)
	if err != nil {
		panic(err)
	}

	_, err = db.Exec(`SELECT create_hypertable('conditions', 'time')`)
	if err != nil {
		panic(err)
	}

	_, err = db.Exec(`
		INSERT INTO conditions (time, location, temperature, humidity)
		VALUES (NOW(), 'office', 70.0, 50.0)
	`)
	if err != nil {
		panic(err)
	}

	rows, err := db.Query(`SELECT time, location, temperature, humidity FROM conditions`)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	for rows.Next() {
		var time string
		var location string
		var temperature, humidity float64
		if err := rows.Scan(&time, &location, &temperature, &humidity); err != nil {
			panic(err)
		}
		fmt.Printf("Time: %s, Location: %s, Temperature: %.2f, Humidity: %.2f\n", time, location, temperature, humidity)
	}

	if err := rows.Err(); err != nil {
		panic(err)
	}
}
func TestDatabaseMilvus(t *testing.T) {
	ctx := context.Background()

	client, err := milvus.NewGrpcClient(ctx, "localhost:19530")
	if err != nil {
		panic(err)
	}
	defer func(client milvus.Client) {
		err := client.Close()
		if err != nil {
			panic(err)
		}
	}(client)

	collectionName := "example_collection"
	schema := &entity.Schema{
		CollectionName: collectionName,
		Description:    "example collection",
		Fields: []*entity.Field{
			{
				Name:       "ID",
				DataType:   entity.FieldTypeInt64,
				PrimaryKey: true,
				AutoID:     true,
			},
			{
				Name:     "Vector",
				DataType: entity.FieldTypeFloatVector,
				TypeParams: map[string]string{
					"dim": "128", // 向量的维度
				},
			},
		},
	}

	err = client.CreateCollection(context.TODO(), schema, 2) // 2 表示副本数量
	if err != nil {
		panic(err)
	}

	vectors := make([][]float32, 10)
	for i := 0; i < 10; i++ {
		vec := make([]float32, 128)
		for j := range vec {
			vec[j] = float32(i) // 示例数据
		}
		vectors[i] = vec
	}

	ids, err := client.Insert(ctx, collectionName, "", entity.NewColumnFloatVector("Vector", 128, vectors))
	if err != nil {
		panic(err)
	}

	fmt.Printf("Inserted IDs: %v\n", ids)

	// queryVectors := vectors[:1]
	searchResult, err := client.Search(ctx, collectionName, []string{}, "", []string{}, []entity.Vector{}, "10", "111", 1, nil)
	if err != nil {
		panic(err)
	}

	for _, result := range searchResult {
		fmt.Printf("Search result: ID=%d, Distance=%f\n", result.IDs, result.Scores)
	}

	// 删除集合
	// err = client.DropCollection(ctx, collectionName)
	// if err != nil {
	// 	panic(err)
	// }
}
