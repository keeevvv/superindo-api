package repository

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-redis/redismock/v9"
	"github.com/keeevvv/superindo-api/models"
	"github.com/stretchr/testify/assert"
)

func TestProductRepository(t *testing.T) {
	db, dbMock, _ := sqlmock.New()
	rdb, rdbMock := redismock.NewClientMock()
	defer db.Close()
	repo := NewProductRepository(db, rdb)

	dummyProducts := []models.Product{
		{ID: 1, Name: "Ayam Broiler", Type: "Protein", Price: 35000},
	}
	jsonData, _ := json.Marshal(dummyProducts)
	cacheKey := "products:Ayam:Protein:price:desc"

	t.Run("GetAllWithCache - Cache Hit", func(t *testing.T) {
		rdbMock.ExpectGet(cacheKey).SetVal(string(jsonData))
		_, err := repo.GetAllWithCache("Ayam", "Protein", "price", "desc")
		assert.NoError(t, err)
		assert.NoError(t, rdbMock.ExpectationsWereMet())
	})

	t.Run("GetAllWithCache - Cache Miss", func(t *testing.T) {
		rdbMock.ClearExpect()
		rdbMock.ExpectGet(cacheKey).RedisNil()

		rows := sqlmock.NewRows([]string{"id", "name", "type", "price", "created_at"}).
			AddRow(1, "Ayam Broiler", "Protein", 35000, time.Time{})

		dbMock.ExpectQuery("SELECT (.+) FROM products").WillReturnRows(rows)

		expectedProducts := []models.Product{
			{ID: 1, Name: "Ayam Broiler", Type: "Protein", Price: 35000, CreatedAt: time.Time{}},
		}
		expectedJSON, _ := json.Marshal(expectedProducts)
		rdbMock.ExpectSet(cacheKey, expectedJSON, 5*time.Minute).SetVal("OK")

		_, err := repo.GetAllWithCache("Ayam", "Protein", "price", "desc")

		assert.NoError(t, err)
		assert.NoError(t, dbMock.ExpectationsWereMet())
		assert.NoError(t, rdbMock.ExpectationsWereMet())
	})

	t.Run("Create Product and Clear Cache", func(t *testing.T) {
		rdbMock.ClearExpect()
		newP := models.Product{Name: "Bayam", Type: "Sayuran", Price: 5000}

		dbMock.ExpectExec("INSERT INTO products").
			WithArgs(newP.Name, newP.Type, newP.Price).
			WillReturnResult(sqlmock.NewResult(1, 1))

		rdbMock.ExpectScan(uint64(0), "products:*", int64(0)).SetVal([]string{"products:test-key"}, 0)
		rdbMock.ExpectDel("products:test-key").SetVal(1)

		err := repo.Create(newP)

		assert.NoError(t, err)
		assert.NoError(t, dbMock.ExpectationsWereMet())
		assert.NoError(t, rdbMock.ExpectationsWereMet())
	})
}