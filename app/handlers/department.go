package handlers

import (
	"employee-app/ent/department"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) ListDepartments(c *fiber.Ctx) error {
	departments, err := h.client.Department.Query().All(c.Context())
	if err != nil {
		return c.Status(500).SendString("部門一覧の取得に失敗しました")
	}
	return h.RenderHTML(c, "departments.html", fiber.Map{
		"Departments": departments,
	})
}

func (h *Handler) NewDepartmentForm(c *fiber.Ctx) error {
	return h.RenderHTML(c, "department_form.html", fiber.Map{
		"Department": nil,
		"IsEdit":     false,
	})
}

func (h *Handler) CreateDepartment(c *fiber.Ctx) error {
	code := c.FormValue("department_code")
	name := c.FormValue("department_name")

	// バリデーション
	if code == "" {
		return c.Status(400).SendString("部門コードは必須です")
	}
	if name == "" {
		return c.Status(400).SendString("部門名は必須です")
	}
	if len(code) > 25 {
		return c.Status(400).SendString("部門コードは25文字以内で入力してください")
	}
	if len(name) > 25 {
		return c.Status(400).SendString("部門名は25文字以内で入力してください")
	}

	// 重複チェック
	exists, _ := h.client.Department.Query().Where(department.DepartmentCode(code)).Exist(c.Context())
	if exists {
		return c.Status(400).SendString("この部門コードは既に登録されています")
	}

	_, err := h.client.Department.Create().
		SetDepartmentCode(code).
		SetDepartmentName(name).
		Save(c.Context())
	if err != nil {
		return c.Status(500).SendString("部門の登録に失敗しました")
	}

	c.Set("HX-Redirect", "/departments")
	return c.SendStatus(200)
}

func (h *Handler) EditDepartmentForm(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	dept, err := h.client.Department.Get(c.Context(), id)
	if err != nil {
		return c.Status(404).SendString("部門が見つかりません")
	}
	return h.RenderHTML(c, "department_form.html", fiber.Map{
		"Department": dept,
		"IsEdit":     true,
	})
}

func (h *Handler) UpdateDepartment(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	name := c.FormValue("department_name")

	if name == "" {
		return c.Status(400).SendString("部門名は必須です")
	}
	if len(name) > 25 {
		return c.Status(400).SendString("部門名は25文字以内で入力してください")
	}

	_, err := h.client.Department.UpdateOneID(id).
		SetDepartmentName(name).
		Save(c.Context())
	if err != nil {
		return c.Status(500).SendString("部門の更新に失敗しました")
	}

	c.Set("HX-Redirect", "/departments")
	return c.SendStatus(200)
}

func (h *Handler) DeleteDepartment(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))

	// 社員が紐づいているかチェック
	dept, err := h.client.Department.Query().
		Where(department.ID(id)).
		WithEmployees().
		Only(c.Context())
	if err != nil {
		return c.Status(404).SendString("部門が見つかりません")
	}
	if len(dept.Edges.Employees) > 0 {
		return c.Status(400).SendString("この部門には社員が登録されているため削除できません")
	}

	if err := h.client.Department.DeleteOneID(id).Exec(c.Context()); err != nil {
		return c.Status(500).SendString("部門の削除に失敗しました")
	}

	return c.SendString("")
}
