package handlers

import (
	"employee-app/ent/employee"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) ListEmployees(c *fiber.Ctx) error {
	employees, err := h.client.Employee.Query().
		WithCompany().
		WithDepartment().
		All(c.Context())
	if err != nil {
		return c.Status(500).SendString("社員一覧の取得に失敗しました")
	}
	return h.RenderHTML(c, "employees.html", fiber.Map{
		"Employees": employees,
	})
}

func (h *Handler) NewEmployeeForm(c *fiber.Ctx) error {
	companies, _ := h.client.Company.Query().All(c.Context())
	departments, _ := h.client.Department.Query().All(c.Context())

	if len(companies) == 0 {
		return c.Status(400).SendString("先に会社を登録してください")
	}

	return h.RenderHTML(c, "employee_form.html", fiber.Map{
		"Employee":    nil,
		"Companies":   companies,
		"Departments": departments,
		"IsEdit":      false,
	})
}

func (h *Handler) CreateEmployee(c *fiber.Ctx) error {
	code := c.FormValue("employee_code")
	empID := c.FormValue("employee_id")
	ageStr := c.FormValue("age")
	companyID, _ := strconv.Atoi(c.FormValue("company_id"))
	departmentID, _ := strconv.Atoi(c.FormValue("department_id"))

	// バリデーション
	if code == "" {
		return c.Status(400).SendString("社員コードは必須です")
	}
	if len(code) > 25 {
		return c.Status(400).SendString("社員コードは25文字以内で入力してください")
	}
	if len(empID) > 25 {
		return c.Status(400).SendString("社員IDは25文字以内で入力してください")
	}
	if companyID == 0 {
		return c.Status(400).SendString("会社は必須です")
	}

	// 重複チェック
	exists, _ := h.client.Employee.Query().Where(employee.EmployeeCode(code)).Exist(c.Context())
	if exists {
		return c.Status(400).SendString("この社員コードは既に登録されています")
	}

	// 会社の存在チェック
	compExists, _ := h.client.Company.Query().Where().First(c.Context())
	if compExists == nil {
		return c.Status(400).SendString("指定された会社が存在しません")
	}

	create := h.client.Employee.Create().
		SetEmployeeCode(code).
		SetCompanyID(companyID)

	if empID != "" {
		create.SetEmployeeID(empID)
	}

	if ageStr != "" {
		age, err := strconv.Atoi(ageStr)
		if err != nil || age <= 0 {
			return c.Status(400).SendString("年齢は正の整数で入力してください")
		}
		create.SetAge(age)
	}

	if departmentID > 0 {
		create.SetDepartmentID(departmentID)
	}

	_, err := create.Save(c.Context())
	if err != nil {
		return c.Status(500).SendString("社員の登録に失敗しました: " + err.Error())
	}

	c.Set("HX-Redirect", "/employees")
	return c.SendStatus(200)
}

func (h *Handler) EditEmployeeForm(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	emp, err := h.client.Employee.Query().
		Where(employee.ID(id)).
		WithCompany().
		WithDepartment().
		Only(c.Context())
	if err != nil {
		return c.Status(404).SendString("社員が見つかりません")
	}

	companies, _ := h.client.Company.Query().All(c.Context())
	departments, _ := h.client.Department.Query().All(c.Context())

	return h.RenderHTML(c, "employee_form.html", fiber.Map{
		"Employee":    emp,
		"Companies":   companies,
		"Departments": departments,
		"IsEdit":      true,
	})
}

func (h *Handler) UpdateEmployee(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	empID := c.FormValue("employee_id")
	ageStr := c.FormValue("age")
	companyID, _ := strconv.Atoi(c.FormValue("company_id"))
	departmentID, _ := strconv.Atoi(c.FormValue("department_id"))

	if companyID == 0 {
		return c.Status(400).SendString("会社は必須です")
	}
	if len(empID) > 25 {
		return c.Status(400).SendString("社員IDは25文字以内で入力してください")
	}

	update := h.client.Employee.UpdateOneID(id).
		SetCompanyID(companyID)

	if empID != "" {
		update.SetEmployeeID(empID)
	} else {
		update.ClearEmployeeID()
	}

	if ageStr != "" {
		age, err := strconv.Atoi(ageStr)
		if err != nil || age <= 0 {
			return c.Status(400).SendString("年齢は正の整数で入力してください")
		}
		update.SetAge(age)
	} else {
		update.ClearAge()
	}

	if departmentID > 0 {
		update.SetDepartmentID(departmentID)
	} else {
		update.ClearDepartment()
	}

	_, err := update.Save(c.Context())
	if err != nil {
		return c.Status(500).SendString("社員の更新に失敗しました")
	}

	c.Set("HX-Redirect", "/employees")
	return c.SendStatus(200)
}

func (h *Handler) DeleteEmployee(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))

	if err := h.client.Employee.DeleteOneID(id).Exec(c.Context()); err != nil {
		return c.Status(500).SendString("社員の削除に失敗しました")
	}

	return c.SendString("")
}
