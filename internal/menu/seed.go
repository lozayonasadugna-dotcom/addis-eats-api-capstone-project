package menu

import "context"

func Seed(ctx context.Context, store *MemoryStore) error {
	dishes := []Dish{
		{ID: "d1", RestaurantID: "r-yod", Name: "Beyaynet", PriceSantim: 32000, IsFasting: true, IsAvailable: true},
		{ID: "d2", RestaurantID: "r-yod", Name: "Doro Wat", PriceSantim: 55000, IsFasting: false, IsAvailable: true},
		{ID: "d3", RestaurantID: "r-yod", Name: "Shiro Tegamino", PriceSantim: 24000, IsFasting: true, IsAvailable: true},
		{ID: "d4", RestaurantID: "r-kategna", Name: "Kitfo", PriceSantim: 62000, IsFasting: false, IsAvailable: true},
		{ID: "d5", RestaurantID: "r-kategna", Name: "Gomen Besiga", PriceSantim: 41000, IsFasting: false, IsAvailable: true},
		{ID: "d6", RestaurantID: "r-kategna", Name: "Firfir Fasting", PriceSantim: 26000, IsFasting: true, IsAvailable: true},
	}
	for _, d := range dishes {
		if err := store.Create(ctx, d); err != nil {
			return err
		}
	}
	return nil
}
