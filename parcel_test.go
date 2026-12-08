package main

import (
	"database/sql"
	"errors"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

var (
	// randSource источник псевдо случайных чисел.
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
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

	// get
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, id, got.Number)
	require.Equal(t, parcel.Client, got.Client)
	require.Equal(t, parcel.Status, got.Status)
	require.Equal(t, parcel.Address, got.Address)
	require.Equal(t, parcel.CreatedAt, got.CreatedAt)

	// delete
	require.NoError(t, store.Delete(id))

	_, err = store.Get(id)
	require.Error(t, err)
	require.True(t, errors.Is(err, sql.ErrNoRows))
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	db := openTestDB(t)
	store := NewParcelStore(db)

	// add
	id, err := store.Add(getTestParcel())
	require.NoError(t, err)
	require.NotZero(t, id)

	// set address
	newAddress := "new test address"
	require.NoError(t, store.SetAddress(id, newAddress))

	// check
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, got.Address)

	require.NoError(t, store.Delete(id))
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	db := openTestDB(t)
	store := NewParcelStore(db)

	// add
	id, err := store.Add(getTestParcel())
	require.NoError(t, err)
	require.NotZero(t, id)

	// set status
	require.NoError(t, store.SetStatus(id, ParcelStatusSent))

	// check
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, got.Status)

	// вернуть в registered, чтобы Delete сработал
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

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))

	// check
	for _, parcel := range storedParcels {
		expected, ok := parcelMap[parcel.Number]
		require.True(t, ok, "лишняя посылка: %d", parcel.Number)
		require.Equal(t, expected.Client, parcel.Client)
		require.Equal(t, expected.Status, parcel.Status)
		require.Equal(t, expected.Address, parcel.Address)
		require.Equal(t, expected.CreatedAt, parcel.CreatedAt)

		require.NoError(t, store.Delete(parcel.Number))
	}
}
