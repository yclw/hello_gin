package hello_dao

import "yclw/hello/internal/model"

type helloDao struct{}

func NewHelloDao() *helloDao {
	return &helloDao{}
}

func (d *helloDao) Hello(name string) model.Hello {
	return model.Hello{Hello: "Hello, " + name}
}
