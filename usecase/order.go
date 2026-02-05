package usecase

import "errors"

type Order struct {
	ID     string
	Amount float64
	Status string
	State  OrderState
}

type OrderState interface {
	ProcessPayment(o *Order) error
	Ship(o *Order) error
	Cancel(o *Order) error
	Name() string
}

func NewOrder() *Order {
	return &Order{
		State: &PendingState{},
	}
}

func (o *Order) SetState(state OrderState) {
	o.State = state
}

func (o *Order) ProcessPayment() error {
	return o.State.ProcessPayment(o)
}

func (o *Order) Ship() error {
	return o.State.Ship(o)
}

func (o *Order) Cancel() error {
	return o.State.Cancel(o)
}

type PendingState struct{}

func (s *PendingState) ProcessPayment(o *Order) error {
	o.SetState(&PaidState{})
	o.Status = "Paid"
	return nil
}

func (s *PendingState) Ship(o *Order) error {
	return errors.New("payment not processed")
}

func (s *PendingState) Cancel(o *Order) error {
	o.SetState(&CanceledState{})
	o.Status = "Canceled"
	return nil
}

func (s *PendingState) Name() string {
	return "Pending"
}

type PaidState struct{}

func (s *PaidState) ProcessPayment(o *Order) error {
	return errors.New("payment already processed")
}

func (s *PaidState) Ship(o *Order) error {
	o.SetState(&ShippedState{})
	o.Status = "Shipped"
	return nil
}

func (s *PaidState) Cancel(o *Order) error {
	o.SetState(&CanceledState{})
	o.Status = "Canceled"
	return nil
}

func (s *PaidState) Name() string {
	return "Paid"
}

type ShippedState struct{}

func (s *ShippedState) ProcessPayment(o *Order) error {
	return errors.New("payment already processed")
}

func (s *ShippedState) Ship(o *Order) error {
	return errors.New("order already shipped")
}

func (s *ShippedState) Cancel(o *Order) error {
	return errors.New("cannot cancel shipped order")
}

func (s *ShippedState) Name() string {
	return "Shipped"
}

type CanceledState struct{}

func (s *CanceledState) ProcessPayment(o *Order) error {
	return errors.New("order is canceled")
}

func (s *CanceledState) Ship(o *Order) error {
	return errors.New("order is canceled")
}

func (s *CanceledState) Cancel(o *Order) error {
	return errors.New("order is already canceled")
}

func (s *CanceledState) Name() string {
	return "Canceled"
}

type DeliveredState struct{}

func (s *DeliveredState) ProcessPayment(o *Order) error {
	return errors.New("payment already processed")
}

func (s *DeliveredState) Ship(o *Order) error {
	return errors.New("order already delivered")
}

func (s *DeliveredState) Cancel(o *Order) error {
	return errors.New("cannot cancel delivered order")
}

func (s *DeliveredState) Name() string {
	return "Delivered"
}
