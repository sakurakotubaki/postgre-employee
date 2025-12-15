package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Employee holds the schema definition for the Employee entity.
type Employee struct {
	ent.Schema
}

// Fields of the Employee.
func (Employee) Fields() []ent.Field {
	return []ent.Field{
		field.String("employee_code").
			Unique().
			NotEmpty().
			MaxLen(25),
		field.String("employee_id").
			Optional().
			MaxLen(25),
		field.Int("age").
			Optional().
			Positive(),
	}
}

// Edges of the Employee.
func (Employee) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("company", Company.Type).
			Ref("employees").
			Unique().
			Required(),
		edge.From("department", Department.Type).
			Ref("employees").
			Unique(),
	}
}
