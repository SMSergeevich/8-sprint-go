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

// openTestDB открывает подключение к tracker.db на время теста.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db := openTestDB(t)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	parcel.Number = id // синхронизируем ожидание с БД

	// get
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel, got) // сравнение всей структуры целиком

	// delete
	require.NoError(t, store.Delete(id))

	// check
	_, err = store.Get(id)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db := openTestDB(t)
	store := NewParcelStore(db)

	// add
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// set address
	newAddress := "new test address"
	require.NoError(t, store.SetAddress(id, newAddress))

	// check
	parcel.Number = id
	parcel.Address = newAddress

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel, got)

	// cleanup
	require.NoError(t, store.Delete(id))
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db := openTestDB(t)
	store := NewParcelStore(db)

	// add
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// set status
	require.NoError(t, store.SetStatus(id, ParcelStatusSent))

	// check
	parcel.Number = id
	parcel.Status = ParcelStatusSent

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel, got)

	// cleanup: возвращаем в registered, чтобы Delete сработал
	require.NoError(t, store.SetStatus(id, ParcelStatusRegistered))
	require.NoError(t, store.Delete(id))
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db := openTestDB(t)
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		// обновляем идентификатор добавленной посылки
		parcels[i].Number = id

		// сохраняем в map для удобной проверки
		parcelMap[id] = parcels[i]
	}

	// cleanup: гарантированно удаляем тестовые посылки даже при падении проверок
	t.Cleanup(func() {
		for _, parcel := range parcels {
			_ = store.Delete(parcel.Number)
		}
	})

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))

	// check
	for _, parcel := range storedParcels {
		expected, ok := parcelMap[parcel.Number]
		require.True(t, ok, "лишняя посылка: %d", parcel.Number)
		require.Equal(t, expected, parcel) // сравнение всей структуры целиком
	}
}
