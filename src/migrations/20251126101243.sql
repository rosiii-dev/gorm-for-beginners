-- Create "credit_cards" table
CREATE TABLE "credit_cards" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  "number" text NULL,
  "customer_id" bigint NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_customers_credit_card" FOREIGN KEY ("customer_id") REFERENCES "customers" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "idx_credit_cards_deleted_at" to table: "credit_cards"
CREATE INDEX "idx_credit_cards_deleted_at" ON "credit_cards" ("deleted_at");
