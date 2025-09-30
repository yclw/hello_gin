package service

import (
	"yclw/hello/internal/dao"
)

type HelloService struct {
	helloDao dao.HelloDao
}

func NewHelloService(helloDao dao.HelloDao) *HelloService {
	return &HelloService{helloDao: helloDao}
}

func (s *HelloService) Hello(name string) string {
	hello := s.helloDao.Hello(name)
	return hello.Hello
}
