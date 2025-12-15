package handlers

import (
	"employee-app/ent/company"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) ListCompanies(c *fiber.Ctx) error {
	companies, err := h.client.Company.Query().All(c.Context())
	if err != nil {
		return c.Status(500).SendString("会社一覧の取得に失敗しました")
	}
	return h.RenderHTML(c, "companies.html", fiber.Map{
		"Companies": companies,
	})
}

func (h *Handler) NewCompanyForm(c *fiber.Ctx) error {
	return h.RenderHTML(c, "company_form.html", fiber.Map{
		"Company": nil,
		"IsEdit":  false,
	})
}

func (h *Handler) CreateCompany(c *fiber.Ctx) error {
	code := c.FormValue("company_code")
	name := c.FormValue("company_name")

	// バリデーション
	if code == "" {
		return c.Status(400).SendString("会社コードは必須です")
	}
	if name == "" {
		return c.Status(400).SendString("会社名は必須です")
	}
	if len(code) > 25 {
		return c.Status(400).SendString("会社コードは25文字以内で入力してください")
	}
	if len(name) > 25 {
		return c.Status(400).SendString("会社名は25文字以内で入力してください")
	}

	// 重複チェック
	exists, _ := h.client.Company.Query().Where(company.CompanyCode(code)).Exist(c.Context())
	if exists {
		return c.Status(400).SendString("この会社コードは既に登録されています")
	}

	_, err := h.client.Company.Create().
		SetCompanyCode(code).
		SetCompanyName(name).
		Save(c.Context())
	if err != nil {
		return c.Status(500).SendString("会社の登録に失敗しました")
	}

	c.Set("HX-Redirect", "/companies")
	return c.SendStatus(200)
}

func (h *Handler) EditCompanyForm(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	comp, err := h.client.Company.Get(c.Context(), id)
	if err != nil {
		return c.Status(404).SendString("会社が見つかりません")
	}
	return h.RenderHTML(c, "company_form.html", fiber.Map{
		"Company": comp,
		"IsEdit":  true,
	})
}

func (h *Handler) UpdateCompany(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	name := c.FormValue("company_name")

	if name == "" {
		return c.Status(400).SendString("会社名は必須です")
	}
	if len(name) > 25 {
		return c.Status(400).SendString("会社名は25文字以内で入力してください")
	}

	_, err := h.client.Company.UpdateOneID(id).
		SetCompanyName(name).
		Save(c.Context())
	if err != nil {
		return c.Status(500).SendString("会社の更新に失敗しました")
	}

	c.Set("HX-Redirect", "/companies")
	return c.SendStatus(200)
}

func (h *Handler) DeleteCompany(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))

	// 社員が紐づいているかチェック
	comp, err := h.client.Company.Query().
		Where(company.ID(id)).
		WithEmployees().
		Only(c.Context())
	if err != nil {
		return c.Status(404).SendString("会社が見つかりません")
	}
	if len(comp.Edges.Employees) > 0 {
		return c.Status(400).SendString("この会社には社員が登録されているため削除できません")
	}

	if err := h.client.Company.DeleteOneID(id).Exec(c.Context()); err != nil {
		return c.Status(500).SendString("会社の削除に失敗しました")
	}

	return c.SendString("")
}
