package repository

import (
	"testing"

	"yingce/backend/internal/model"
)

func TestAdminUsersTeamFilter(t *testing.T) {
	repo, db := newTeamWalletTestRepo(t)
	if err := db.Model(&model.TeamMembership{}).Where("id = ?", "member-1").Update("status", "left").Error; err != nil {
		t.Fatal(err)
	}
	for filter, want := range map[string]string{"team": "owner", "any": "owner", "none": "member"} {
		users, total, err := repo.AdminUsers("", "", "", "", filter, 1, 0)
		if err != nil || total != 1 || len(users) != 1 || users[0].ID != want {
			t.Fatalf("filter %q: users=%v total=%d err=%v", filter, users, total, err)
		}
	}
	names, err := repo.AdminUserTeamNames([]string{"member", "owner"})
	if err != nil || len(names["member"]) != 0 || len(names["owner"]) != 1 || names["owner"][0] != "团队" {
		t.Fatalf("team names=%v err=%v", names, err)
	}
}
