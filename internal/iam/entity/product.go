package entity

type Product string

const (
	ProductQRalias Product = "qralias"
	ProductMenu    Product = "menu"
)

func (p Product) Valid() bool {
	return p == ProductQRalias || p == ProductMenu
}
