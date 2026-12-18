package models

import (
	"DynamicAdmin/config"
	"errors"
	"strings"
)

var ErrGroupNameTaken = errors.New("page section group name already exists")

type PageSectionGroup struct {
	ID            int64  `json:"id"`
	MenuID        int64  `json:"menu_id"`
	ParentGroupID int64  `json:"parent_group_id"`
	Name          string `json:"name"`
}

const pageSectionGroupColumns = `id, menu_id, COALESCE(parent_group_id, 0), name`

func GetPageSectionGroup(id int64) (PageSectionGroup, error) {
	var g PageSectionGroup
	err := config.DB.QueryRow(`
		SELECT `+pageSectionGroupColumns+` FROM page_section_groups WHERE id = $1
	`, id).Scan(&g.ID, &g.MenuID, &g.ParentGroupID, &g.Name)
	return g, err
}

func GetPageSectionGroups(menuID, parentGroupID int64) ([]PageSectionGroup, error) {
	rows, err := config.DB.Query(`
		SELECT `+pageSectionGroupColumns+`
		FROM page_section_groups
		WHERE menu_id = $1 AND parent_group_id IS NOT DISTINCT FROM NULLIF($2::bigint, 0)
		ORDER BY id ASC
	`, menuID, parentGroupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := []PageSectionGroup{}
	for rows.Next() {
		var g PageSectionGroup
		if err := rows.Scan(&g.ID, &g.MenuID, &g.ParentGroupID, &g.Name); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

func CreatePageSectionGroup(menuID, parentGroupID int64, name string) (int64, error) {
	var id int64
	err := config.DB.QueryRow(`
		INSERT INTO page_section_groups (menu_id, parent_group_id, name)
		VALUES ($1, NULLIF($2::bigint, 0), $3)
		RETURNING id
	`, menuID, parentGroupID, name).Scan(&id)
	return id, groupNameError(err)
}

func RenamePageSectionGroup(id int64, name string) error {
	res, err := config.DB.Exec(`
		UPDATE page_section_groups SET name = $1, updated_at = NOW() WHERE id = $2
	`, name, id)
	if err != nil {
		return groupNameError(err)
	}
	return mustAffect(res)
}

func DeletePageSectionGroup(id int64) ([]string, error) {
	rows, err := config.DB.Query(`
		WITH RECURSIVE groups_tree AS (
			SELECT id FROM page_section_groups WHERE id = $1
			UNION ALL
			SELECT g.id FROM page_section_groups g JOIN groups_tree t ON g.parent_group_id = t.id
		)
		SELECT COALESCE(i.image, '')
		FROM page_section_images i
		JOIN page_sections s ON s.id = i.page_section_id
		WHERE s.group_id IN (SELECT id FROM groups_tree)
	`, id)
	if err != nil {
		return nil, err
	}
	files := []string{}
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			rows.Close()
			return nil, err
		}
		if f != "" {
			files = append(files, f)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	res, err := config.DB.Exec(`DELETE FROM page_section_groups WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	if err := mustAffect(res); err != nil {
		return nil, err
	}
	return files, nil
}

func groupNameError(err error) error {
	if err != nil && strings.Contains(err.Error(), "idx_page_section_groups_unique_name") {
		return ErrGroupNameTaken
	}
	return err
}
