package order

type Role string

const (
	RoleCustomer   Role = "customer"
	RoleCourier    Role = "courier"
	RoleRestaurant Role = "restaurant"
)

type transition struct {
	from Status
	to   Status
	role Role
}

var allowedTransitions = map[transition]bool{
	{StatusPending, StatusAccepted, RoleRestaurant}:   true,
	{StatusPending, StatusRejected, RoleRestaurant}:   true,
	{StatusPending, StatusCancelled, RoleCustomer}:    true,
	{StatusAccepted, StatusPreparing, RoleRestaurant}: true,
	{StatusPreparing, StatusOnTheWay, RoleCourier}:    true,
	{StatusOnTheWay, StatusDelivered, RoleCourier}:    true,
}

func CanTransition(from, to Status, role Role) bool {
	return allowedTransitions[transition{from: from, to: to, role: role}]
}
