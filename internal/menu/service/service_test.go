package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sebarray/sebarraytech/internal/menu/entity"
)

func TestCreateStore(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	svc.now = func() time.Time { return time.Unix(10, 0).UTC() }
	svc.newID = func() string { return "store-1" }
	svc.newPublicID = func() (string, error) { return "public-1", nil }

	store, err := svc.CreateStore(context.Background(), "user-1", "  Cafe Norte  ", "5491111111111", "  cafe.norte.mp  ")
	if err != nil {
		t.Fatalf("CreateStore() error = %v", err)
	}

	if store.Name != "Cafe Norte" || store.PaymentAlias != "cafe.norte.mp" || store.PublicID != "public-1" || !store.Active {
		t.Fatalf("store = %+v", store)
	}
}

func TestAddItemRequiresOwnedStore(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)

	_, err := svc.AddItem(context.Background(), "user-1", "missing", "Cafe", "", 120000, "category-1", "", "", true, 0)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("AddItem() error = %v, want ErrNotFound", err)
	}
}

func TestAddItemRequiresCategory(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	repo.stores["store-1"] = entity.Store{ID: "store-1", UserID: "user-1"}

	_, err := svc.AddItem(context.Background(), "user-1", "store-1", "Cafe", "", 120000, "", "", "", true, 0)
	if !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("AddItem() error = %v, want ErrInvalidInput", err)
	}
}

func TestAddItemRequiresOwnedCategory(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	repo.stores["store-1"] = entity.Store{ID: "store-1", UserID: "user-1"}
	repo.stores["store-2"] = entity.Store{ID: "store-2", UserID: "user-1"}
	repo.categories["category-1"] = entity.Category{ID: "category-1", StoreID: "store-2", Name: "Promos"}

	_, err := svc.AddItem(context.Background(), "user-1", "store-1", "Cafe", "", 120000, "category-1", "", "", true, 0)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("AddItem() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateItemRequiresCategory(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	repo.stores["store-1"] = entity.Store{ID: "store-1", UserID: "user-1"}
	repo.items["item-1"] = entity.Item{ID: "item-1", StoreID: "store-1", Name: "Cafe"}

	_, err := svc.UpdateItem(context.Background(), "user-1", "item-1", "store-1", "Cafe", "", 120000, "", "", "", true, 0)
	if !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("UpdateItem() error = %v, want ErrInvalidInput", err)
	}
}

func TestCreateCategory(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	svc.now = func() time.Time { return time.Unix(10, 0).UTC() }
	svc.newID = func() string { return "category-1" }
	repo.stores["store-1"] = entity.Store{ID: "store-1", UserID: "user-1"}

	category, err := svc.CreateCategory(context.Background(), "user-1", "store-1", "  Cafeteria  ", 2)
	if err != nil {
		t.Fatalf("CreateCategory() error = %v", err)
	}
	if category.Name != "Cafeteria" || category.SortOrder != 2 {
		t.Fatalf("category = %+v", category)
	}
}

func TestCreateCategoryReturnsExistingByName(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	svc.newID = func() string { return "category-2" }
	repo.stores["store-1"] = entity.Store{ID: "store-1", UserID: "user-1"}
	repo.categories["category-1"] = entity.Category{ID: "category-1", StoreID: "store-1", Name: "Promos", SortOrder: 1}

	category, err := svc.CreateCategory(context.Background(), "user-1", "store-1", "  promos  ", 5)
	if err != nil {
		t.Fatalf("CreateCategory() error = %v", err)
	}
	if category.ID != "category-1" {
		t.Fatalf("category.ID = %q, want category-1", category.ID)
	}
	if len(repo.categories) != 1 {
		t.Fatalf("repo.categories length = %d, want 1", len(repo.categories))
	}
}

func TestListItemsRequiresOwnedStore(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	repo.stores["store-1"] = entity.Store{ID: "store-1", UserID: "user-2"}

	_, err := svc.ListItems(context.Background(), "user-1", "store-1")
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("ListItems() error = %v, want ErrNotFound", err)
	}
}

func TestCreateEmployeeNormalizesUsername(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	svc.now = func() time.Time { return time.Unix(10, 0).UTC() }
	svc.newID = func() string { return "employee-1" }

	employee, err := svc.CreateEmployee(context.Background(), "user-1", "  Caja_Noche  ", "password123")
	if err != nil {
		t.Fatalf("CreateEmployee() error = %v", err)
	}

	if employee.Username != "caja_noche" || employee.OwnerUserID != "user-1" || !employee.Active {
		t.Fatalf("employee = %+v", employee)
	}
	if employee.PasswordHash == "" {
		t.Fatal("employee password hash is empty")
	}
}

func TestLoginEmployeeIssuesToken(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	svc.newID = func() string { return "session-1" }

	if _, err := svc.CreateEmployee(context.Background(), "user-1", "caja", "password123"); err != nil {
		t.Fatalf("CreateEmployee() error = %v", err)
	}

	token, err := svc.LoginEmployee(context.Background(), "caja", "password123")
	if err != nil {
		t.Fatalf("LoginEmployee() error = %v", err)
	}
	if token.Token == "" || token.Employee.Username != "caja" {
		t.Fatalf("token = %+v", token)
	}
}

func TestDeleteStore(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	repo.stores["store-1"] = entity.Store{ID: "store-1", UserID: "user-1"}

	if err := svc.DeleteStore(context.Background(), "user-1", "store-1"); err != nil {
		t.Fatalf("DeleteStore() error = %v", err)
	}
	if _, ok := repo.stores["store-1"]; ok {
		t.Fatal("store was not deleted")
	}
}

func TestDeleteStoreRequiresOwnedStore(t *testing.T) {
	repo := newFakeMenuRepo()
	svc := New(repo)
	repo.stores["store-1"] = entity.Store{ID: "store-1", UserID: "user-2"}

	err := svc.DeleteStore(context.Background(), "user-1", "store-1")
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("DeleteStore() error = %v, want ErrNotFound", err)
	}
}

type fakeMenuRepo struct {
	stores     map[string]entity.Store
	categories map[string]entity.Category
	items      map[string]entity.Item
	employees  map[string]entity.Employee
	sessions   map[string]string
}

func newFakeMenuRepo() *fakeMenuRepo {
	return &fakeMenuRepo{
		stores:     map[string]entity.Store{},
		categories: map[string]entity.Category{},
		items:      map[string]entity.Item{},
		employees:  map[string]entity.Employee{},
		sessions:   map[string]string{},
	}
}

func (r *fakeMenuRepo) CreateStore(_ context.Context, store *entity.Store) error {
	r.stores[store.ID] = *store
	return nil
}

func (r *fakeMenuRepo) ListStoresByUser(_ context.Context, userID string) ([]entity.Store, error) {
	stores := []entity.Store{}
	for _, store := range r.stores {
		if store.UserID == userID {
			stores = append(stores, store)
		}
	}
	return stores, nil
}

func (r *fakeMenuRepo) ListAllStores(_ context.Context) ([]entity.Store, error) {
	stores := []entity.Store{}
	for _, store := range r.stores {
		stores = append(stores, store)
	}
	return stores, nil
}

func (r *fakeMenuRepo) GetStoreByIDForUser(_ context.Context, storeID string, userID string) (*entity.Store, error) {
	store, ok := r.stores[storeID]
	if !ok || store.UserID != userID {
		return nil, entity.ErrNotFound
	}
	return &store, nil
}

func (r *fakeMenuRepo) UpdateStoreSettings(_ context.Context, store *entity.Store, userID string) error {
	current, ok := r.stores[store.ID]
	if !ok || current.UserID != userID {
		return entity.ErrNotFound
	}
	r.stores[store.ID] = *store
	return nil
}

func (r *fakeMenuRepo) DeleteStore(_ context.Context, storeID string, userID string) error {
	store, ok := r.stores[storeID]
	if !ok || store.UserID != userID {
		return entity.ErrNotFound
	}
	delete(r.stores, storeID)
	return nil
}

func (r *fakeMenuRepo) CreateCategory(_ context.Context, category *entity.Category) error {
	r.categories[category.ID] = *category
	return nil
}

func (r *fakeMenuRepo) ListCategoriesByStoreForUser(_ context.Context, storeID string, userID string) ([]entity.Category, error) {
	store, ok := r.stores[storeID]
	if !ok || store.UserID != userID {
		return nil, entity.ErrNotFound
	}

	categories := []entity.Category{}
	for _, category := range r.categories {
		if category.StoreID == storeID {
			categories = append(categories, category)
		}
	}
	return categories, nil
}

func (r *fakeMenuRepo) GetCategoryByIDForStoreForUser(_ context.Context, categoryID string, storeID string, userID string) (*entity.Category, error) {
	store, ok := r.stores[storeID]
	if !ok || store.UserID != userID {
		return nil, entity.ErrNotFound
	}
	category, ok := r.categories[categoryID]
	if !ok || category.StoreID != storeID {
		return nil, entity.ErrNotFound
	}
	return &category, nil
}

func (r *fakeMenuRepo) DeleteCategory(_ context.Context, categoryID string, userID string) error {
	category, ok := r.categories[categoryID]
	if !ok {
		return entity.ErrNotFound
	}
	store, ok := r.stores[category.StoreID]
	if !ok || store.UserID != userID {
		return entity.ErrNotFound
	}
	delete(r.categories, categoryID)
	return nil
}

func (r *fakeMenuRepo) CreateItem(_ context.Context, item *entity.Item) error {
	r.items[item.ID] = *item
	return nil
}

func (r *fakeMenuRepo) ListItemsByStoreForUser(_ context.Context, storeID string, userID string) ([]entity.Item, error) {
	store, ok := r.stores[storeID]
	if !ok || store.UserID != userID {
		return nil, entity.ErrNotFound
	}

	items := []entity.Item{}
	for _, item := range r.items {
		if item.StoreID == storeID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (r *fakeMenuRepo) UpdateItem(_ context.Context, item *entity.Item, userID string) error {
	store, ok := r.stores[item.StoreID]
	if !ok || store.UserID != userID {
		return entity.ErrNotFound
	}
	if _, ok := r.items[item.ID]; !ok {
		return entity.ErrNotFound
	}
	r.items[item.ID] = *item
	return nil
}

func (r *fakeMenuRepo) DeleteItem(_ context.Context, itemID string, userID string) error {
	item, ok := r.items[itemID]
	if !ok {
		return entity.ErrNotFound
	}
	store, ok := r.stores[item.StoreID]
	if !ok || store.UserID != userID {
		return entity.ErrNotFound
	}
	delete(r.items, itemID)
	return nil
}

func (r *fakeMenuRepo) CreateEmployee(_ context.Context, employee *entity.Employee) error {
	if _, ok := r.employees[employee.Username]; ok {
		return entity.ErrUsernameInUse
	}
	r.employees[employee.Username] = *employee
	return nil
}

func (r *fakeMenuRepo) ListEmployeesByOwner(_ context.Context, ownerUserID string) ([]entity.Employee, error) {
	employees := []entity.Employee{}
	for _, employee := range r.employees {
		if employee.OwnerUserID == ownerUserID {
			employees = append(employees, employee)
		}
	}
	return employees, nil
}

func (r *fakeMenuRepo) GetEmployeeByUsername(_ context.Context, username string) (*entity.Employee, error) {
	employee, ok := r.employees[username]
	if !ok || !employee.Active {
		return nil, entity.ErrNotFound
	}
	return &employee, nil
}

func (r *fakeMenuRepo) CreateEmployeeSession(_ context.Context, session *entity.EmployeeSession) error {
	r.sessions[session.TokenHash] = session.EmployeeID
	return nil
}

func (r *fakeMenuRepo) GetEmployeeByTokenHash(_ context.Context, tokenHash string) (*entity.Employee, error) {
	employeeID, ok := r.sessions[tokenHash]
	if !ok {
		return nil, entity.ErrUnauthorized
	}
	for _, employee := range r.employees {
		if employee.ID == employeeID {
			return &employee, nil
		}
	}
	return nil, entity.ErrUnauthorized
}

func (r *fakeMenuRepo) GetPublicMenu(_ context.Context, publicID string) (*entity.PublicMenu, error) {
	for _, store := range r.stores {
		if store.PublicID == publicID && store.Active {
			items := []entity.Item{}
			for _, item := range r.items {
				items = append(items, item)
			}
			return &entity.PublicMenu{Store: store, Items: items}, nil
		}
	}
	return nil, entity.ErrNotFound
}
