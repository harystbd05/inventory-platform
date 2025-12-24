package usecase

import (
	"context"
	"time"

	"inventory-service/internal/domain"
)

/*
   ===== Interfaces =====
*/

type InventoryRepository interface {
	Create(ctx context.Context, inv domain.Inventory) error
	GetBySKU(ctx context.Context, sku string) (domain.Inventory, error)
	List(ctx context.Context, limit, offset int) ([]domain.Inventory, error)
	Update(ctx context.Context, inv domain.Inventory) error
	DeleteBySKU(ctx context.Context, sku string) error
}

type EventPublisher interface {
	Publish(ctx context.Context, topic string, key string, payload []byte) error
}

type Clock interface {
	Now() time.Time
}

/*
   ===== Clock =====
*/

type realClock struct{}

func (realClock) Now() time.Time {
	return time.Now().UTC()
}

/*
   ===== Usecase =====
*/

type InventoryUsecase struct {
	repo  InventoryRepository
	pub   EventPublisher
	clock Clock
	topic string
}

func NewInventoryUsecase(
	repo InventoryRepository,
	pub EventPublisher,
	topic string,
) *InventoryUsecase {
	return &InventoryUsecase{
		repo:  repo,
		pub:   pub,
		clock: realClock{},
		topic: topic,
	}
}

/*
   ===== Create =====
*/

type CreateInput struct {
	SKU      string
	Name     string
	Quantity int
}

func (u *InventoryUsecase) Create(
	ctx context.Context,
	in CreateInput,
) (domain.Inventory, error) {

	if in.SKU == "" || in.Name == "" || in.Quantity < 0 {
		return domain.Inventory{}, domain.ErrInvalidInput
	}

	now := u.clock.Now()
	inv := domain.NewInventory(in.SKU, in.Name, in.Quantity, now)

	if err := u.repo.Create(ctx, inv); err != nil {
		return domain.Inventory{}, err
	}

	_ = u.pub.Publish(
		ctx,
		u.topic,
		inv.SKU,
		[]byte(`{"type":"created","sku":"`+inv.SKU+`"}`),
	)

	return inv, nil
}

/*
   ===== Get By SKU =====
*/

type GetBySKUInput struct {
	SKU string
}

func (u *InventoryUsecase) GetBySKU(
	ctx context.Context,
	in GetBySKUInput,
) (domain.Inventory, error) {

	if in.SKU == "" {
		return domain.Inventory{}, domain.ErrInvalidInput
	}

	return u.repo.GetBySKU(ctx, in.SKU)
}

/*
   ===== List =====
*/

type ListInput struct {
	Limit  int
	Offset int
}

func (u *InventoryUsecase) List(
	ctx context.Context,
	in ListInput,
) ([]domain.Inventory, error) {

	limit := in.Limit
	offset := in.Offset

	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	return u.repo.List(ctx, limit, offset)
}

/*
   ===== Update =====
*/

type UpdateInput struct {
	SKU      string
	Name     string
	Quantity int
}

func (u *InventoryUsecase) Update(
	ctx context.Context,
	in UpdateInput,
) (domain.Inventory, error) {

	if in.SKU == "" {
		return domain.Inventory{}, domain.ErrInvalidInput
	}
	if in.Name == "" && in.Quantity < 0 {
		return domain.Inventory{}, domain.ErrInvalidInput
	}

	// load existing state
	inv, err := u.repo.GetBySKU(ctx, in.SKU)
	if err != nil {
		return domain.Inventory{}, err
	}

	now := u.clock.Now()

	if in.Name != "" {
		inv.Rename(in.Name, now)
	}
	if in.Quantity >= 0 {
		inv.SetQuantity(in.Quantity, now)
	}

	if err := u.repo.Update(ctx, inv); err != nil {
		return domain.Inventory{}, err
	}

	_ = u.pub.Publish(
		ctx,
		u.topic,
		inv.SKU,
		[]byte(`{"type":"updated","sku":"`+inv.SKU+`"}`),
	)

	return inv, nil
}

/*
   ===== Delete =====
*/

type DeleteInput struct {
	SKU string
}

func (u *InventoryUsecase) Delete(
	ctx context.Context,
	in DeleteInput,
) error {

	if in.SKU == "" {
		return domain.ErrInvalidInput
	}

	// ensure exists (business invariant)
	if _, err := u.repo.GetBySKU(ctx, in.SKU); err != nil {
		return err
	}

	if err := u.repo.DeleteBySKU(ctx, in.SKU); err != nil {
		return err
	}

	_ = u.pub.Publish(
		ctx,
		u.topic,
		in.SKU,
		[]byte(`{"type":"deleted","sku":"`+in.SKU+`"}`),
	)

	return nil
}
