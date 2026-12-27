package rbac

import (
	"slices"
	"testing"
)

func TestSet(t *testing.T) {
	s := NewSet(OrderView, OrderCreate)
	if !s.Has(OrderView) || s.Has(UserManage) {
		t.Fatal("Has sai")
	}
	if !s.HasAll([]string{OrderCreate}) || s.HasAll([]string{OrderCreate, RoleManage}) {
		t.Fatal("HasAll sai")
	}
	if m := s.Missing([]string{OrderView, RoleManage, UserManage}); !slices.Equal(m, []string{RoleManage, UserManage}) {
		t.Fatalf("Missing = %v", m)
	}
	if l := s.List(); !slices.Equal(l, []string{OrderCreate, OrderView}) {
		t.Fatalf("List = %v", l)
	}
}
