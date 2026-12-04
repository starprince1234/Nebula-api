package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type APIKeyQuotaRequest struct {
	ent.Schema
}

func (APIKeyQuotaRequest) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "api_key_quota_requests"}}
}

func (APIKeyQuotaRequest) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDMixin{}, TimeMixin{}}
}

func (APIKeyQuotaRequest) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("api_key_id", uuid.UUID{}).Immutable(),
		field.UUID("owner_user_id", uuid.UUID{}).Immutable(),
		field.UUID("organization_id", uuid.UUID{}).Immutable(),
		field.UUID("project_id", uuid.UUID{}).Immutable(),
		field.UUID("mentor_reviewer_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("teacher_reviewer_id", uuid.UUID{}).Optional().Nillable(),
		field.Int64("current_monthly_credits_milli").NonNegative().Max(1_000_000_000_000),
		field.Int64("requested_monthly_credits_milli").NonNegative().Max(1_000_000_000_000),
		field.Int64("mentor_approved_monthly_credits_milli").Optional().Nillable().NonNegative().Max(1_000_000_000_000),
		field.Int64("teacher_approved_monthly_credits_milli").Optional().Nillable().NonNegative().Max(1_000_000_000_000),
		field.String("reason").NotEmpty().MaxLen(1000),
		field.Enum("status").
			Values("pending_mentor", "pending_teacher", "approved", "rejected").
			Default("pending_mentor"),
		field.Time("mentor_reviewed_at").Optional().Nillable(),
		field.String("mentor_comment").Optional().Nillable().MaxLen(1000),
		field.Time("teacher_reviewed_at").Optional().Nillable(),
		field.String("teacher_comment").Optional().Nillable().MaxLen(1000),
	}
}

func (APIKeyQuotaRequest) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("api_key", APIKey.Type).
			Ref("quota_requests").
			Field("api_key_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.From("owner", User.Type).
			Ref("quota_requests").
			Field("owner_user_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.From("organization", Organization.Type).
			Ref("quota_requests").
			Field("organization_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.From("project", Project.Type).
			Ref("quota_requests").
			Field("project_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.From("mentor_reviewer", User.Type).
			Ref("mentor_reviewed_quota_requests").
			Field("mentor_reviewer_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.From("teacher_reviewer", User.Type).
			Ref("teacher_reviewed_quota_requests").
			Field("teacher_reviewer_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (APIKeyQuotaRequest) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("api_key_id").
			Unique().
			Annotations(entsql.IndexWhere("status IN ('pending_mentor', 'pending_teacher')")),
		index.Fields("status", "created_at"),
		index.Fields("project_id", "status", "created_at"),
		index.Fields("owner_user_id", "created_at"),
	}
}
