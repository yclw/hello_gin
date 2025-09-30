package dao

import "yclw/hello/internal/model"

type HelloDao interface {
	Hello(name string) model.Hello
}
