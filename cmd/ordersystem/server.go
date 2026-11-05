package main

import (
	"github.com/alexedwards/scs/v2"
	"github.com/dys2p/digitalgoods/userdb"
	"github.com/dys2p/eco/lang"
	"github.com/dys2p/eco/payment"
	"github.com/dys2p/ordersystem"
)

type Server struct {
	DB             *ordersystem.DB
	Langs          lang.Languages
	PaymentMethods []payment.Method
	Sessions       *scs.SessionManager
	Users          userdb.Authenticator
}
