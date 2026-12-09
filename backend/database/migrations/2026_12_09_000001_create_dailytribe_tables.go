package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDailytribeTables(ctx context.Context) error {
	if err := schema.Create(ctx, "tribes", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.String("goal")
		table.Text("description").Nullable()
		table.Integer("days").Default(14)
		table.String("proof_type")
		table.Decimal("stake_amount", 10, 2).Default(0)
		table.String("invite_code").Unique()
		table.ForeignID("owner_id").References("users").CascadeOnDelete()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "tribe_members", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("tribe_id").Constrained().CascadeOnDelete()
		table.Timestamp("joined_at").UseCurrent()
		table.Primary("user_id", "tribe_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "challenges", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("description").Nullable()
		table.Enum("type", "free", "money", "sponsored")
		table.Integer("duration_days")
		table.Decimal("stake_amount", 10, 2).Nullable()
		table.Enum("proof_method", "photo", "api", "referee")
		table.Enum("status", "active", "completed", "cancelled").Default("active")
		table.ForeignID("creator_id").References("users").CascadeOnDelete()
		table.ForeignID("tribe_id").Nullable().Constrained().NullOnDelete()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "pacts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("tribe_id").Nullable().Constrained().NullOnDelete()
		table.String("title")
		table.Integer("days").Default(14)
		table.Text("evidence").Nullable()
		table.String("friend_name").Nullable()
		table.Enum("status", "active", "completed", "failed").Default("active")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "verifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pact_id").Nullable().Constrained().CascadeOnDelete()
		table.String("provider")
		table.String("username")
		table.String("goal_keyword").Nullable()
		table.String("external_id").Nullable()
		table.Float("confidence").Default(0)
		table.Enum("status", "pending", "verified", "rejected").Default("pending")
		table.Text("message").Nullable()
		table.Timestamp("verified_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.JSON("payload").Nullable()
		table.Boolean("read").Default(false)
		table.Timestamps()
	})
}
