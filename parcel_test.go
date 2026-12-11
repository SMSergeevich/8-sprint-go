package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// openTestDB открывает подключение к tracker.db и гарантирует наличие схемы.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)

	require.NoError(t, initSchema(db))

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	db := openTestDB(t)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)
	parcel.Number = id

	// get
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel, got)

	// delete
	require.NoError(t, store.Delete(id))

	// check
	_, err = store.Get(id)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	db := openTestDB(t)
	store := NewParcelStore(db)

	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	newAddress := "new test address"
	require.NoError(t, store.SetAddress(id, newAddress))

	parcel.Number = id
	parcel.Address = newAddress

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel, got)

	require.NoError(t, store.Delete(id))
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	db := openTestDB(t)
	store := NewParcelStore(db)

	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	require.NoError(t, store.SetStatus(id, ParcelStatusSent))

	parcel.Number = id
	parcel.Status = ParcelStatusSent

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel, got)

	// cleanup: возвращаем registered, чтобы Delete сработал
	require.NoError(t, store.SetStatus(id, ParcelStatusRegistered))
	require.NoError(t, store.Delete(id))
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	db := openTestDB(t)
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	t.Cleanup(func() {
		for _, parcel := range parcels {
			_ = store.Delete(parcel.Number)
		}
	})

	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))

	for _, parcel := range storedParcels {
		expected, ok := parcelMap[parcel.Number]
		require.True(t, ok, "лишняя посылка: %d", parcel.Number)
		require.Equal(t, expected, parcel)
	}
}
