//go:build !js

package services

import (
	"fmt"
	"github.com/23jdd/Linear/desktop/resources"
)

type User struct {
	ID    int
	Name  string
	Roles []string
}
type UserService struct{ resources *resources.Store }

func NewUserService(store *resources.Store) *UserService { return &UserService{resources: store} }
func (*UserService) GetUser(id int) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("ID must be positive")
	}
	return User{ID: id, Name: "Tom", Roles: []string{"Editor", "Viewer"}}, nil
}
func (s *UserService) ExportUser(id int) (resources.Resource, error) {
	user, err := s.GetUser(id)
	if err != nil {
		return resources.Resource{}, err
	}
	return s.resources.Bytes("user.txt", []byte(fmt.Sprintf("%d: %s", user.ID, user.Name)))
}
func (s *UserService) ReleaseResource(id string) { s.resources.Release(id) }
